---
id: sightmap-256d
title: 'browser keys: send a key sequence in one command'
status: shorn
type: feature
priority: 2
created: '2026-11-18T18:23:16Z'
parent: sightmap-ce26
tags:
- browser
- plumb-pilot
- plumb-r1
prs:
- https://github.com/sightmap/sightmap/pull/560
---

Plumb round 1 (F18): sightmap runs sent 27/77/47 multi-key sequences one `keypress` per command (167/210/172 presses), e.g. G then M, S then 3, Cmd+K then typing. `sightmap browser keys 'g m'` or `keypress g m Escape` with an optional inter-key delay; `type` for text into the focused element. Fewer commands and no sleeps between keys.

#### 2026-11-19T01:49:28Z

*tracker-design · kind: move · from: hairy · to: shaving · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAFwLw5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-11-19T03:16:53Z

*tracker-design*

Measured in iteration 2 (/sightmap/doks/topics/agent-browser-affordances.md#i2-settle-eval-hints-the-loop-in-usage): eval 31%→2%, state 17%→44%, sleeps 453→83. On branch browser-state-verbs (2b848e1), not yet a PR.

#### 2026-11-19T03:16:55Z

*tracker-design · kind: move · from: shaving · to: shorn · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAFwLw5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: shaving -> shorn

#### 2026-11-24T18:41:44Z

*tracker-design*

Landed: merged to sightmap `main` as [sightmap#560](https://github.com/sightmap/sightmap/pull/560) (squash `8286231`, 2026-11-24).
