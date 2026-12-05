---
id: sightmap-da42
title: 'Skills: lead with component queries, get and expect; say eval is the last resort'
status: shorn
type: feature
priority: 2
created: '2026-11-18T18:23:17Z'
parent: sightmap-ce26
tags:
- browser
- plumb-pilot
- plumb-r1
prs:
- https://github.com/sightmap/sightmap/pull/560
---

Plumb round 1 (F18): the sightmap arm used the corpus in 6–8% of its commands; `sightmap-browser`'s examples and the Potemkin browser notes don't steer it there. Once get/expect/keys exist, rewrite the quick reference around observe (snapshot, get) → act (click/fill/keys by query) → check (expect), and show eval only for what no verb covers. Measure: corpus-touching share of commands in the next run.

#### 2026-11-19T01:49:28Z

*tracker-design · kind: move · from: hairy · to: shaving · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAFwLw5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-11-19T03:16:24Z

*tracker-design*

Skill and usage lead with observe→act→check; i2's agent followed it. Stays open until the branch lands.

#### 2026-11-19T06:21:06Z

*tracker-design*

In PR #560.

#### 2026-11-24T17:52:58Z

*Joel Webber · kind: move · from: shaving · to: shorn*

moved: shaving -> shorn

#### 2026-11-24T17:52:58Z

*Joel Webber · kind: change*

Landed #560

#### 2026-11-24T18:41:45Z

*tracker-design*

Landed: merged to sightmap `main` as [sightmap#560](https://github.com/sightmap/sightmap/pull/560) (squash `8286231`, 2026-11-24).
