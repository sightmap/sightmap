---
id: sightmap-fd94.1
title: '''Same-route view hijack: two views on one route (diff files) silently resolve'
status: shorn
type: bug
priority: 1
created: '2026-07-27T03:30:09Z'
parent: sightmap-fd94
tags:
- corpus
source: https://github.com/sightmap/sightmap/issues/65
---

Plane 0.15.5 eval Phase 5 ('silent, corrupting'). Two views with the SAME route: in different files: the alphabetically-earlier file silently wins; the other view's components stop applying (observed T1 24->15, orphans 16->273) with no warning. Most-specific-wins (753d) handles scoring; this is the TIE/duplicate-route case across files. Fix: detect multiple views matching a route at equal specificity and warn (validate + ideally snapshot), naming the files and which wins. Public: sightmap/sightmap#65.
