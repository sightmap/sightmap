---
id: sightmap-c1d2
title: Make the browser daemon durable across one-shot shell invocations
status: shorn
type: bug
priority: 1
created: '2026-07-27T23:46:02Z'
parent: sightmap-d5ee
tags:
- browser
- daemon
- reliability
source: https://github.com/sightmap/sightmap/issues/126
---

The daemon started by 'browser start' gets reaped when the launching shell tears down, even under nohup — so an agent driving via non-interactive one-shot shells (each command in a fresh shell) loses the session between commands. Observed repeatedly: 'browser start &' in one command, then the next command reports the CDP endpoint unreachable / session gone. Workarounds today: run a whole flow in a single shell, or (per earlier post-mortem) nohup+background and hope. Real fix: fully daemonize (detach into its own session/process group via setsid/double-fork, dissociate from the parent shell's controlling terminal and process group) so 'browser start' returns and the daemon survives independently. Ties into the broader daemon-owns-Chrome work. Discovered while validating SPA nav against Plane.

#### 2026-07-31T18:10:58Z

New-user breaker: session dies between one-shot shell invocations (the default agent driving model). Corroborated again in an agent evaluation run (browser start foreground; must nohup). Prioritizing as a first-run blocker; needs an upstream issue.

#### 2026-08-26T13:59:54Z

Now under herd [sightmap-d5ee](/sightmap/yaks/d5/sightmap-d5ee.md) as the DETACH/durability + honest-status child. #126 is being reshaped to cover the whole launch problem space (detach + headless/sandbox auto-handling + honest status); the headless/sandbox half is split into sibling 2eac, docs into 6689. This yak stays the core: fully daemonize (setsid/double-fork) so start returns and survives one-shot shells, and make status reflect true daemon+Chrome state.

#### 2026-08-26T15:04:02Z

Detach + honest-status implemented in PR #276 (https://github.com/sightmap/sightmap/pull/276), base main, part of #126. start --detach setsid-daemonizes + returns; status probes :7891 and reports degraded when reaped. Verified end-to-end on headless Chrome (detach survives separate shells; kill -9 -> degraded; stop reaps clean). Awaiting review.