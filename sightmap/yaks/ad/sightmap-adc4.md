---
id: sightmap-adc4
title: 'browser --settle on navigate/click/keys: wait for the DOM to stop changing, replacing sleep-after-action'
status: shorn
type: feature
priority: 1
created: '2026-11-19T01:49:23Z'
tags:
- agent-affordances
- browser
---

Iteration 1: 453 sleeps; 174 precede an eval and 81 a get. After an action the agent wants the page settled and has no condition to state, so expect doesn't fit. Add --settle (no mutations for ~300 ms, capped, default cap 3 s) to navigate, click, keys (and fill, drag), reporting how long it took.

#### 2026-11-19T01:50:20Z

*agent · kind: move · from: hairy · to: shaving · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAFwLw5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-11-19T01:55:45Z

*agent*

Built in sightmap 6a029ad; measured in iteration 2.

#### 2026-11-19T03:16:53Z

*agent*

Measured in iteration 2: eval 31%→2%, state 17%→44%, sleeps 453→83. On branch browser-state-verbs (2b848e1), not yet a PR.

#### 2026-11-19T03:16:56Z

*agent · kind: move · from: shaving · to: shorn · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAFwLw5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: shaving -> shorn
