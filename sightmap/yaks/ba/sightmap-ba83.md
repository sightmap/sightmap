---
id: sightmap-ba83
title: browser start --attach silently ignores --detach (attached daemon runs foreground)
status: shorn
type: bug
priority: 2
created: '2026-09-11T17:58:39Z'
tags:
- browser
- cli
- daemon
source: https://github.com/sightmap/sightmap/issues/450
---

start dispatches --attach before the --detach branch in cmd/sightmap/cmd_browser_start.go, so --attach --detach silently ignores --detach: the attached daemon runs foreground and holds the shell (agents relying on --detach appear to hang; an interrupt reaps it). runAttachedSession does not even receive detachFlag, so there is no detach path in attach mode. Fix: honor --detach in attach mode (background like the owned-launch path) or fail/warn loudly. Workaround: nohup sightmap browser start --attach ... </dev/null >log 2>&1 &. Found live while attaching to real Chrome on :9999 for a staging app (CfT cannot complete managed SSO). Related: [sightmap-d5ee](/sightmap/yaks/d5/sightmap-d5ee.md) (agent-friendly launch incl. detach), [sightmap-e463](/sightmap/yaks/e4/sightmap-e463.md) (opt-in CDP attach mode). p2: real agent-facing papercut but has an easy nohup workaround -- bump if it bites more.

#### 2026-12-22T21:50:26Z

*yak-tidy-2212*

Already fixed upstream: 51b0becc (#539): the detach branch runs before attach. GitHub #450 can be closed. Found in a triage of open browser yaks against v0.43.0 (code inspection).

#### 2026-12-22T21:50:27Z

*yak-tidy-2212 · kind: move · from: hairy · to: shaving · thread: ksQQra4Mqt-1RaqlOPxk4d5HZJLOAMg8P5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-12-22T21:50:28Z

*yak-tidy-2212 · kind: move · from: shaving · to: shorn · thread: ksQQra4Mqt-1RaqlOPxk4d5HZJLOAMg8P5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: shaving -> shorn

#### 2026-12-22T21:50:28Z

*yak-tidy-2212 · kind: change · section: none*

No user-facing change.
