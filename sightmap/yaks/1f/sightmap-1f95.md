---
id: sightmap-1f95
title: 'browser run: script several browser steps in one call, with assertions, for journeys'
status: shorn
type: feature
priority: 2
created: '2026-11-18T18:23:16Z'
tags:
- browser
- agent-pilot
- agent-affordances
prs:
- https://github.com/sightmap/sightmap/pull/560
---

In an agent-run test pilot (round 1), agents put 4–10 tool commands in one shell call and wrote their own wrappers (functions, /tmp scripts) to drive journeys; a Playwright-driven comparison run used `run-code` for the same. Proposal: `sightmap browser run FILE|-` executing a small step list (navigate, click QUERY, keys, fill, expect, get, screenshot) against one session, stopping at the first failed expect with the step, the observed value and a scoped snapshot. Journeys become replayable checks an agent can rerun after each change, built from corpus queries, which is the hypothesis this agent evaluation run is chasing.

#### 2026-11-19T04:23:07Z

*agent · kind: move · from: hairy · to: shaving · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAFwLw5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-11-19T04:29:46Z

*agent*

Built in sightmap 189382e: browser run FILE|- (steps = browser subcommands, one per line; stops at the first failing step with line, failure, page URL and title; --keep-going, --quiet; navigate paths resolve against the origin). Checked live on J8 against a test app: passes in 9 s, a broken step reports the observed peek text. Measuring in i3.

#### 2026-11-19T05:51:22Z

*agent*

Measured in i3: 17 step files, 419 steps, ~1,100 steps executed in 45-58 runs; direct commands 828→158; sleeps 83→3; 29 failed runs, each followed by an app fix (8) or a script fix (18).

#### 2026-11-19T05:51:23Z

*agent · kind: move · from: shaving · to: shorn · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAFwLw5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: shaving -> shorn

#### 2026-11-24T18:41:45Z

*agent*

Landed: merged to sightmap `main` as [sightmap#560](https://github.com/sightmap/sightmap/pull/560) (squash `8286231`, 2026-11-24).
