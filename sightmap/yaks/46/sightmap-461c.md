---
id: sightmap-461c
title: 'browser get: text for every match by default, text*= documented where agents look'
status: shorn
type: feature
priority: 1
created: '2026-11-19T01:49:24Z'
parent: sightmap-ce26
tags:
- plumb-r1
- browser
---

Iteration 1: subagent evals read innerText/textContent 185 times, mostly of components with no text property in the corpus. get already reports the text built-in; make sure the default output always includes it (truncated) and that --help shows 'expect X --prop text*=…' / '--text'.

#### 2026-11-19T01:50:21Z

*tracker-design · kind: move · from: hairy · to: shaving · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAFwLw5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-11-19T01:55:47Z

*tracker-design*

Built in sightmap 6a029ad (potemkin 1fb3cb1 for the notes); measured in iteration 2 ([sightmap-ce26](/sightmap/yaks/ce/sightmap-ce26.md)).

#### 2026-11-19T03:16:54Z

*tracker-design*

Measured in iteration 2 (/sightmap/doks/topics/agent-browser-affordances.md#i2-settle-eval-hints-the-loop-in-usage): eval 31%→2%, state 17%→44%, sleeps 453→83. On branch browser-state-verbs (2b848e1), not yet a PR.

#### 2026-11-19T03:16:56Z

*tracker-design · kind: move · from: shaving · to: shorn · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAFwLw5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: shaving -> shorn
