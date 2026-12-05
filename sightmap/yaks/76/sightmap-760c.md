---
id: sightmap-760c
title: 'browser get: read a component''s corpus properties by query, instead of eval'
status: shorn
type: feature
priority: 2
created: '2026-11-18T18:23:14Z'
parent: sightmap-ce26
tags:
- browser
- plumb-pilot
- plumb-r1
prs:
- https://github.com/sightmap/sightmap/pull/560
---

Plumb round 1 (2026-11-18, pilot-log F18): 57–69% of the sightmap arm's `browser eval` bodies (and 60–77% of the Playwright arm's) find an element by `data-component` and read its `data-*` attributes or text. Per run, S-1/S-2/S-3: listing an attribute over all instances 56/147/61, reading one component's text 54/198/53, one component's attribute 34/60/33, counting instances 7/41/13. Those are exactly the `properties` the corpus defines. Proposal: `sightmap browser get 'IssueRow[identifier=WEB-143]' [--prop status]` returns the component's extracted properties (and text) as JSON; `get 'IssueRow' --all [--props identifier,group]` lists them for every instance; `--count`. Same query grammar as click/fill. Measure: share of evals replaced in the next run.

#### 2026-11-19T01:49:26Z

*tracker-design · kind: move · from: hairy · to: shaving · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAFwLw5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-11-19T03:16:52Z

*tracker-design*

Measured in iteration 2 (/sightmap/doks/topics/agent-browser-affordances.md#i2-settle-eval-hints-the-loop-in-usage): eval 31%→2%, state 17%→44%, sleeps 453→83. On branch browser-state-verbs (2b848e1), not yet a PR.

#### 2026-11-19T03:16:55Z

*tracker-design · kind: move · from: shaving · to: shorn · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAFwLw5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: shaving -> shorn

#### 2026-11-24T18:41:42Z

*tracker-design*

Landed: merged to sightmap `main` as [sightmap#560](https://github.com/sightmap/sightmap/pull/560) (squash `8286231`, 2026-11-24).
