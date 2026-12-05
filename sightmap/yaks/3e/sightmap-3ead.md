---
id: sightmap-3ead
title: 'OOTB multi-agent isolation: stop concurrent sessions from crosstalking'
status: shorn
type: bug
priority: 2
created: '2026-07-26T01:30:37Z'
tags:
- browser
- session
- crosstalk
---

A second agent using sightmap in another directory kept getting its daemon stomped (a successful snapshot, then 'browser status: unreachable' during read-only commands). Root-caused to three vectors:

PRIMARY — shared session file + existing-Chrome reuse. sessionFilePath() (browser/launcher.go, cmd_browser.go) returns .sightmap/.session only when the CWD literally contains .sightmap/; otherwise it falls back to the GLOBAL $TMPDIR/sightmap-session. Note this ignores --sightmap-dir entirely — point the tools at a corpus elsewhere and the session file is the shared global path. Then cmd_browser_start.go lines ~62-86 ('Detect existing Chrome for this site') reads that session file and, if the port is alive, opens a tab in the EXISTING Chrome and returns — so agent B silently piggybacks on agent A's browser. A stop/pkill from either then kills both.

SECONDARY — profile keyed by cwd basename. resolvedProfile = ~/.sightmap/profiles/<cfg.Name || basename(cwd)>. Two projects with the same basename share a Chrome profile dir -> singleton profile-lock contention.

TERTIARY — pkill -f sightmap as a cleanup idiom kills every daemon machine-wide. browser stop already targets the session pgid; skills should steer to it and never suggest pkill.

Proposed OOTB fixes to evaluate: (a) key the session file to the resolved profile/corpus (e.g. write it inside the profile dir, or hash the abs corpus path) so concurrent sessions never share one and the existing-Chrome check only ever matches the caller's OWN prior session; (b) have the existing-Chrome reuse verify the corpus/profile matches before reusing; (c) derive the profile name from the abs corpus path, not just the basename. Relates to [sightmap-85a4](/sightmap/yaks/85/sightmap-85a4.md) (single-owner RPC) but is narrower and shippable independently.

#### 2026-07-26T01:53:17Z

Fixed in PR #31. Primary vector (shared session file → existing-Chrome reuse) fixed by keying the session file to --sightmap-dir (<dir>/.session); the existing-Chrome check now only matches the caller's own corpus. Threaded --sightmap-dir through all session-aware commands (status/stop/tabs, navigate/eval, interactions, console/network, sel-probe, bounds) and resolve --addr lazily from that corpus's session file. Also fixed a cross-daemon port collision discovered while testing: server bound :port (IPv6 wildcard) while Chrome CDP bound 127.0.0.1 (IPv4), so FindFreePort's :port probe missed Chrome's loopback bind and a second daemon's server could grab a first's CDP port — fixed by probing/binding 127.0.0.1 consistently. Verified two concurrent daemons on default ports are fully isolated (session/profile/ports/routing/devtools). Added TestSessionFileIsolationByCorpus. Secondary vector (profile keyed by cfg.Name||basename) left as-is: different-named corpora now get distinct profiles AND distinct sessions, so it only bites two DIFFERENT corpora that share a cfg.Name — rare misconfig. Also observed but not addressed: the persistent profile restores prior tabs on each start (tab accumulation) — minor, could be a follow-up.