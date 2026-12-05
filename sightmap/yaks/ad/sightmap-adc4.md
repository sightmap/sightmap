---
id: sightmap-adc4
title: 'browser --settle on navigate/click/keys: wait for the DOM to stop changing, replacing sleep-after-action'
status: shorn
type: feature
priority: 1
created: '2026-11-19T01:49:23Z'
parent: sightmap-ce26
tags:
- plumb-r1
- browser
---

Iteration 1 (/sightmap/doks/topics/agent-browser-affordances.md#i1): 453 sleeps; 174 precede an eval and 81 a get. After an action the agent wants the page settled and has no condition to state, so expect doesn't fit. Add --settle (no mutations for ~300 ms, capped, default cap 3 s) to navigate, click, keys (and fill, drag), reporting how long it took.

#### 2026-11-19T01:50:20Z

*tracker-design · kind: move · from: hairy · to: shaving · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAFwLw5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-11-19T01:55:45Z

*tracker-design*

Built in sightmap 6a029ad (potemkin 1fb3cb1 for the notes); measured in iteration 2 ([sightmap-ce26](/sightmap/yaks/ce/sightmap-ce26.md)).

#### 2026-11-19T03:16:53Z

*tracker-design*

Measured in iteration 2 (/sightmap/doks/topics/agent-browser-affordances.md#i2-settle-eval-hints-the-loop-in-usage): eval 31%→2%, state 17%→44%, sleeps 453→83. On branch browser-state-verbs (2b848e1), not yet a PR.

#### 2026-11-19T03:16:56Z

*tracker-design · kind: move · from: shaving · to: shorn · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAFwLw5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: shaving -> shorn
