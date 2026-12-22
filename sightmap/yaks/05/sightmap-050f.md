---
id: sightmap-050f
title: Watch a component property over time (flicker / optimistic-update checks)
status: shorn
type: feature
priority: 2
created: '2026-11-16T21:48:49Z'
parent: sightmap-cd4b
tags:
- browser
- agent-pilot
---

To prove J10's optimistic update doesn't flicker at ?latency=1500, I hand-wrote a MutationObserver via browser eval that recorded which group WEB-143's row sat in, then read window.__trace after the action. Polling snapshots misses sub-second flips. Want something like: sightmap browser watch 'IssueRow[identifier="WEB-143"]' --prop group --for 3s (start, then act from another command, then print the timeline of property changes with ms offsets), or a --watch QUERY.PROP flag on act commands. Same need for 'appears then disappears' toasts, spinners, skeletons.

#### 2026-12-22T21:50:18Z

*yak-tidy-2212*

Already fixed upstream: `browser watch` (#622) streams query and property changes as timed JSON lines. Found in a triage of open browser yaks against v0.43.0 (code inspection).

#### 2026-12-22T21:50:19Z

*yak-tidy-2212 · kind: move · from: hairy · to: shaving · thread: ksQQra4Mqt-1RaqlOPxk4d5HZJLOAMg8P5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-12-22T21:50:19Z

*yak-tidy-2212 · kind: move · from: shaving · to: shorn · thread: ksQQra4Mqt-1RaqlOPxk4d5HZJLOAMg8P5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: shaving -> shorn

#### 2026-12-22T21:50:19Z

*yak-tidy-2212 · kind: change · section: none*

No user-facing change.
