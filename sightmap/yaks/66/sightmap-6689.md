---
id: sightmap-6689
title: Close browser-start doc/skill gaps + CLI flag inconsistencies
status: shorn
type: task
priority: 2
created: '2026-07-26T01:30:51Z'
parent: sightmap-d5ee
tags:
- skills
- docs
- cli
---

From the concurrent-agent post-mortem — gaps between the docs/skills and the implementation:

1. browser start is a FOREGROUND daemon ('Press Ctrl-C to stop'), but the sightmap-browser skill presents it as a returning setup step that 'writes .sightmap/.session'. In a non-interactive shell it must be backgrounded (nohup ... &) or it blocks/gets reaped. Document this explicitly and show the background pattern.

2. Fresh-session initial tab. The other agent reported that after 'start --url' (headless) status showed tabs:(none), and navigate/snapshot then failed with 'no content tab open' until they ran 'tabs new <URL>'. In non-headless testing 'start --url' DID create a tab, so this may be headless-specific (no initial tab created / navigate of tabs[0] no-ops) or a crosstalk artifact (reused Chrome). Investigate headless initial-tab creation; and regardless, document tabs new as the recovery when a session has no content tab.

3. --sightmap-dir is accepted by start/navigate/snapshot/validate but REJECTED by console list / network list ('flag provided but not defined'). Either accept-and-ignore it on the devtools commands for a uniform surface, or document why they differ.

4. The skill line 'Writes .sightmap/.session' is misleading — the session file only lands in .sightmap/.session when CWD contains .sightmap/, else $TMPDIR/sightmap-session (see the isolation yak). Clarify once the isolation fix lands.

#### 2026-07-26T02:17:44Z

Chip's eval adds a corpus-resolution transparency gap: with a nested src/.sightmap, commands run from src/ silently load the nested corpus (default --sightmap-dir='.sightmap' resolves against cwd) with no indication of which corpus was loaded. Add a brief 'loaded N views from <resolved-dir>' line (stderr) so it's obvious which corpus/backing session a command is using — especially relevant alongside the per-corpus session-file change in PR #31.

#### 2026-07-26T15:37:50Z

Plane eval adds two more CLI/consistency gaps: (1) the 'report' command demands a view 'url:' field that the spec/schema forbid (CLI requires a field the schema rejects — reconcile: add url: to spec, derive it, or drop the requirement); (2) 'browser start --headless' prints an empty tab id ('● ready … tab=') while docs show an ID (also seen in Top Five). Both are surface inconsistencies to clean up alongside the foreground-daemon/tabs-new docs.

#### 2026-08-25T01:42:22Z

Corroborated + one addition from an external cold-start run (calcifer/hearth, v0.26.1 Linux; see herd [sightmap-faa7](/sightmap/yaks/fa/sightmap-faa7.md)). Item 1 (foreground daemon reaped in non-interactive shell) reproduced exactly: after browser start, CDP :7892 stayed up (Chrome is launched detached) but the in-process sightmap HTTP server on :7891 was gone, so network/console failed with connection refused while the agent could not verify request matching. ADDITION: browser status reported the session HEALTHY (it probes only the CDP endpoint), masking the dead :7891 server. Consider having status also probe the :7891 HTTP server and report it separately, so a reaped-daemon / server-down state is not shown as running.

#### 2026-08-26T13:59:54Z

Now the DOC/SKILL child of herd [sightmap-d5ee](/sightmap/yaks/d5/sightmap-d5ee.md) (tool fixes: c1d2 detach + 2eac headless/sandbox). Concrete skill edits to make (from a hung-forever agent session):
1) sightmap-browser 'Session management': add a lead paragraph stating browser start is a long-running FOREGROUND daemon that holds the shell by design; every other command is a thin client that returns immediately. Interactive: run start in its own terminal, drive from another.
2) CORRECTION to the naive nohup pattern: for the one-shot-agent model, nohup+& is NOT reliable (c1d2/#126 - daemon reaped between commands even under nohup). Until --detach lands, the pattern that works is a SINGLE-shell flow (start &, commands, stop in one invocation), NOT nohup-across-separate-commands. Keep the good rule: a hanging CLIENT command means the daemon is absent -> check status, don't wait it out.
3) Headless/sandbox advice: on a headless Linux/container host, start needs '--headless --chrome-flag=--no-sandbox' or Chrome dies at launch ('Missing X server or ' / 'No usable sandbox'). See 2eac.
4) browser start table row + a Gotcha mirroring 'Stale session files'. Authoring Phase 0 twin: add '(blocks the shell; see sightmap-browser Session management)'.
CORROBORATION: overlay :7891 now starts on a clean launch (old finding-1 gone) and status distinguishes no-session/running - so my earlier 'status masks dead :7891' note is partly addressed; the residual is status probing CDP only (tracked in c1d2).

#### 2026-08-26T15:09:22Z

Daemon-lifecycle DOCS shipped in PR #279 (https://github.com/sightmap/sightmap/pull/279), stacked on #277, part of #126. sightmap-browser Session management + authoring Phase 0 now teach the foreground-daemon behavior and --detach (survives one-shot shells), plus headless/sandbox + degraded-status notes. REMAINING (not in this PR, tangential to d5ee): initial-tab-in-headless, --sightmap-dir on console/network list, report url: field, corpus-resolution transparency line. These stay open under 6689.