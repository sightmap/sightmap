---
id: sightmap-3a5f
title: 'Step-boundary primitives: wait-for --component and act --expect-view (postconditions)'
status: dead
type: feature
priority: 2
created: '2026-07-26T15:37:02Z'
tags:
- browser
- interaction
- testing
source: https://github.com/sightmap/sightmap/issues/48
---

Chip's Plane test suite (.sightmap/tests/) had to hand-roll 'wait until content renders' via eval-polling loops because the SPA lands on a loading shell first and snapshotting too early is the #1 flakiness source. Two primitives would make Sightmap a solid test/macro step substrate: (1) generalize 'wait-for' to component queries — 'browser wait-for --component "WorkItemRow"' (wait until a sightmap component matches), so 'wait until component matches' is the default step boundary instead of wall-clock sleeps; (2) an act-with-postcondition form — 'browser click --expect-view ProjectsList' (or --expect-component) that performs the action AND asserts the resulting view/component state atomically, returning nonzero on postcondition failure. This directly removes the recurring 'clicked an SPA anchor by id but it didn't navigate' flake class (Phase 4, 3/4 runs) and is the shared building block for both the test suite and the macro engine. Origin: Plane eval Part 2 §3/§4.

#### 2026-12-22T21:50:56Z

*yak-tidy-2212*

Obviated: `wait-for --component` exists (#84) and `expect` covers waiting on a postcondition (#560). An action that carries its own postcondition is a sightkick procedure step (a caused event followed by an observed state with `within:`), not a sightmap primitive. GitHub #48 can be closed.

#### 2026-12-22T21:50:57Z

*yak-tidy-2212 · kind: move · from: hairy · to: dead · thread: ksQQra4Mqt-1RaqlOPxk4d5HZJLOAMg8P5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> dead
