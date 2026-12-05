---
id: sightmap-10af
title: 'expect: geometry assertions, and bounds as a run step'
status: shorn
type: task
priority: 3
created: '2026-11-21T04:30:12Z'
parent: sightmap-cd4b
tags:
- plumb-pilot
prs:
- https://github.com/sightmap/sightmap/pull/566
---

#### 2026-11-21T04:30:13Z

*tracker-design*

Layout rules (a dialog 720px wide +-2, top 96 +-4, centered) need eval with getBoundingClientRect. bounds exists but is not a run step and asserts nothing. Something like expect Q --box 'width=720~2,top=96~4' or built-in width/top/left properties would cover most layout checks. potemkin-816a.

#### 2026-11-21T22:48:33Z

*tracker-design · kind: move · from: hairy · to: shaving · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAHRPMpIBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-11-21T22:48:33Z

*tracker-design*

Branch expect-geometry (e556560, stacked on expect-query-negation): get/expect expose left/top/width/height/right/bottom (viewport CSS px, from the extracted tree's bounds; matches getBoundingClientRect live) and --prop compares numbers (N~T, >=, <=, >, <). CRE-17, CYC-28, CYC-18 converted. Not done: bounds as a run step for sub-element geometry; computed style (colour, weight).

#### 2026-11-21T22:48:34Z

*tracker-design · kind: move · from: shaving · to: shorn · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAHRPMpIBxBCA0aLJyrhJPreUvVwLftHG*

moved: shaving -> shorn

#### 2026-11-24T18:15:58Z

*tracker-design*

Code in review: PR #566 (stack #567, expect-affordances).

#### 2026-11-24T18:40:48Z

*tracker-design · kind: move · from: shorn · to: hairy · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAHRPMpIBxBCA0aLJyrhJPreUvVwLftHG*

moved: shorn -> hairy

#### 2026-11-24T18:40:49Z

*tracker-design · kind: move · from: hairy · to: shaving · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAHRPMpIBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-11-24T18:41:15Z

*tracker-design*

Back to shaving: the code is written but not merged. It is in review as [sightmap#566](https://github.com/sightmap/sightmap/pull/566), part of stack [#567](https://github.com/sightmap/sightmap/pull/564), so this yak shears when that PR merges to `main`, not before.

#### 2026-12-03T05:45:02Z

*Joel Webber · kind: move · from: shaving · to: shorn*

moved: shaving -> shorn

#### 2026-12-03T05:45:02Z

*Joel Webber · kind: change*

Merged
