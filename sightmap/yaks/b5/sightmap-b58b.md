---
id: sightmap-b58b
title: 'Self-teaching output: commands point at get/expect where agents reached for eval'
status: shorn
type: feature
priority: 1
created: '2026-11-19T01:49:23Z'
parent: sightmap-ce26
tags:
- plumb-r1
- browser
---

Iteration 1: 9 subagents did 442 of 570 turns, never read the skill, and wrote 335 evals against 120 gets (the parent: 12 evals, 56 gets). Agents learn from command output. eval prints a one-line hint when its script reads data-component attributes/text (use get) or polls (use expect); actions mention the settle flag; usage text carries the observe/act/check loop.

#### 2026-11-19T01:50:21Z

*tracker-design · kind: move · from: hairy · to: shaving · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAFwLw5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-11-19T01:55:46Z

*tracker-design*

Built in sightmap 6a029ad (potemkin 1fb3cb1 for the notes); measured in iteration 2 ([sightmap-ce26](/sightmap/yaks/ce/sightmap-ce26.md)).

#### 2026-11-19T03:16:54Z

*tracker-design*

Measured in iteration 2 (/sightmap/doks/topics/agent-browser-affordances.md#i2-settle-eval-hints-the-loop-in-usage): eval 31%→2%, state 17%→44%, sleeps 453→83. On branch browser-state-verbs (2b848e1), not yet a PR.

#### 2026-11-19T03:16:56Z

*tracker-design · kind: move · from: shaving · to: shorn · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAFwLw5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: shaving -> shorn
