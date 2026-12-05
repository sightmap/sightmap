---
id: sightmap-4f8a
title: 'expect: query-string and negated text conditions'
status: shorn
type: task
priority: 3
created: '2026-11-21T04:30:14Z'
parent: sightmap-cd4b
tags:
- plumb-pilot
prs:
- https://github.com/sightmap/sightmap/pull/566
---

#### 2026-11-21T04:30:14Z

*tracker-design*

expect --url compares the path only, so ?peek=WEB-120 needs eval; and there is no negated text condition (--text-absent / --prop text!*=). Both came up in the first dozen compiled census checks. potemkin-816a.

#### 2026-11-21T22:48:32Z

*tracker-design · kind: move · from: hairy · to: shaving · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAHRPMpIBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-11-21T22:48:33Z

*tracker-design*

Branch expect-query-negation (7cb0a1d, stacked on click-stays-put): expect --query NAME=VALUE (NAME= absent, != differs) and --no-text S. COL-109's ?peek= evals converted.

#### 2026-11-21T22:48:34Z

*tracker-design · kind: move · from: shaving · to: shorn · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAHRPMpIBxBCA0aLJyrhJPreUvVwLftHG*

moved: shaving -> shorn

#### 2026-11-24T18:15:58Z

*tracker-design*

Code in review: PR #566 (stack #567, expect-affordances).

#### 2026-11-24T18:40:46Z

*tracker-design · kind: move · from: shorn · to: hairy · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAHRPMpIBxBCA0aLJyrhJPreUvVwLftHG*

moved: shorn -> hairy

#### 2026-11-24T18:40:47Z

*tracker-design · kind: move · from: hairy · to: shaving · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAHRPMpIBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-11-24T18:41:14Z

*tracker-design*

Back to shaving: the code is written but not merged. It is in review as [sightmap#566](https://github.com/sightmap/sightmap/pull/566), part of stack [#567](https://github.com/sightmap/sightmap/pull/564), so this yak shears when that PR merges to `main`, not before.

#### 2026-12-03T05:45:23Z

*Joel Webber · kind: move · from: shaving · to: shorn*

moved: shaving -> shorn

#### 2026-12-03T05:45:23Z

*Joel Webber · kind: change*

Merged.
