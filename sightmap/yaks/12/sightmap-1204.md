---
id: sightmap-1204
title: 'browser run: variables (get --as) and $((...)) arithmetic'
status: shorn
type: feature
priority: 3
created: '2026-11-21T22:48:35Z'
parent: sightmap-cd4b
tags:
- plumb-pilot
prs:
- https://github.com/sightmap/sightmap/pull/566
---

#### 2026-11-21T22:48:35Z

*tracker-design*

Branch run-variables (a6028fd, stacked on expect-geometry): get Q --count --as N / get Q --props F --as V; later steps expand $N (shadows env) and $((N - 1)); steps re-split as they run. CYC-18 and INB-05 stashes converted. Timing assertions (stays for 800 ms, not before T) remain a separate gap.

#### 2026-11-21T22:48:35Z

*tracker-design · kind: move · from: hairy · to: shaving · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAHRPMpIBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-11-21T22:48:36Z

*tracker-design · kind: move · from: shaving · to: shorn · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAHRPMpIBxBCA0aLJyrhJPreUvVwLftHG*

moved: shaving -> shorn

#### 2026-11-24T18:15:59Z

*tracker-design*

Code in review: PR #566 (stack #567, expect-affordances).

#### 2026-11-24T18:40:50Z

*tracker-design · kind: move · from: shorn · to: hairy · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAHRPMpIBxBCA0aLJyrhJPreUvVwLftHG*

moved: shorn -> hairy

#### 2026-11-24T18:40:51Z

*tracker-design · kind: move · from: hairy · to: shaving · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAHRPMpIBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-11-24T18:41:16Z

*tracker-design*

Back to shaving: the code is written but not merged. It is in review as [sightmap#566](https://github.com/sightmap/sightmap/pull/566), part of stack [#567](https://github.com/sightmap/sightmap/pull/564), so this yak shears when that PR merges to `main`, not before.

#### 2026-12-03T05:45:41Z

*Joel Webber · kind: move · from: shaving · to: shorn*

moved: shaving -> shorn

#### 2026-12-03T05:45:41Z

*Joel Webber · kind: change*

Merged
