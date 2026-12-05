---
id: sightmap-07ee
title: 'browser run: no console step (assert no errors / read console) and no tabs resize step'
status: hairy
type: feature
priority: 2
created: '2026-11-24T02:15:01Z'
parent: sightmap-cd4b
tags:
- browser
- plumb-pilot
---

#### 2026-11-24T02:15:24Z

*tracker-design*

run scripts can't assert 'no console errors' while a page renders (7 gallery checks hooked console in an iframe via eval), and tabs resize isn't a run step (checks needing a short viewport added filler data instead). Want: an 'expect --console-errors 0' (or 'console --errors --since-step') step and 'tabs resize W H' allowed in run.

#### 2026-12-03T23:56:31Z

*tracker-design*

~12 checks need a console assertion: `expect --console error [--text] [--count]` or `--no-console-errors` over a step range.
