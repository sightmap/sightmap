---
id: sightmap-de63
title: browser expect / wait-for on component properties, replacing sleep + eval polling
status: shorn
type: feature
priority: 2
created: '2026-11-18T18:23:15Z'
tags:
- browser
- agent-pilot
- agent-affordances
prs:
- https://github.com/sightmap/sightmap/pull/560
---

In an agent-run test pilot (round 1), sightmap runs used 191/585/268 `sleep`s (279/629/362 s of fixed waits) around their actions, then an eval to read the result. `wait-for --component` exists but takes no property condition and was used 0–33 times per run. Proposal: `sightmap browser expect 'IssueRow[identifier=WEB-120]' --prop group=status:done [--timeout 5s]` (and `--count N`, `--gone`, `--url PATH`, `--title T`, `--focused`) that polls until true, exits non-zero with the observed value when it isn't. That is both the wait and the assertion, so a check is one command.

#### 2026-11-19T01:49:27Z

*agent · kind: move · from: hairy · to: shaving · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAFwLw5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-11-19T03:16:52Z

*agent*

Measured in iteration 2: eval 31%→2%, state 17%→44%, sleeps 453→83. On branch browser-state-verbs (2b848e1), not yet a PR.

#### 2026-11-19T03:16:55Z

*agent · kind: move · from: shaving · to: shorn · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAFwLw5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: shaving -> shorn

#### 2026-11-24T18:41:43Z

*agent*

Landed: merged to sightmap `main` as [sightmap#560](https://github.com/sightmap/sightmap/pull/560) (squash `8286231`, 2026-11-24).
