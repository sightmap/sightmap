---
id: sightmap-6a9d
title: 'browser click: centering scroll moved a toolbar under the mouse, so a repeat click hit the neighbour'
status: shorn
type: bug
priority: 2
created: '2026-11-21T22:24:14Z'
parent: sightmap-cd4b
tags:
- plumb-pilot
prs:
- https://github.com/sightmap/sightmap/pull/564
---

#### 2026-11-21T22:24:33Z

*tracker-design*

locateForClick did scrollIntoView(inline:center), which scrolls overflow:hidden ancestors. A tooltip (500 ms hover) overflowing the toolbar widened it, the scroll moved the content, the tooltip closed, scroll snapped back, and the click landed 68px left (Display instead of Details). Fixed on branch click-stays-put (3d74a6e, stacked on expect-lists): on-screen targets are not scrolled; others use inline:nearest. Verified 4/4 alternating clicks on the Plumb cycle Details toggle (was 1/2). Found by the census pre-pass (potemkin-816a); the old check had worked around it with eval.

#### 2026-11-21T22:24:49Z

*tracker-design · kind: move · from: hairy · to: shaving · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAHRPMpIBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-11-21T22:24:50Z

*tracker-design · kind: move · from: shaving · to: shorn · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAHRPMpIBxBCA0aLJyrhJPreUvVwLftHG*

moved: shaving -> shorn

#### 2026-11-24T18:15:55Z

*tracker-design*

Code in review: PR #564 (stack #567, browser-fixes, commit d104375).

#### 2026-11-24T18:40:41Z

*tracker-design · kind: move · from: shorn · to: hairy · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAHRPMpIBxBCA0aLJyrhJPreUvVwLftHG*

moved: shorn -> hairy

#### 2026-11-24T18:40:42Z

*tracker-design · kind: move · from: hairy · to: shaving · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAHRPMpIBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-11-24T18:41:12Z

*tracker-design*

Back to shaving: the code is written but not merged. It is in review as [sightmap#564](https://github.com/sightmap/sightmap/pull/564), part of stack [#567](https://github.com/sightmap/sightmap/pull/564), so this yak shears when that PR merges to `main`, not before.

#### 2026-12-03T05:44:47Z

*Joel Webber · kind: move · from: shaving · to: shorn*

moved: shaving -> shorn

#### 2026-12-03T05:44:47Z

*Joel Webber · kind: change*

Merged.
