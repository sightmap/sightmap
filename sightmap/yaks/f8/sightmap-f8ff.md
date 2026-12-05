---
id: sightmap-f8ff
title: Areas as a use, not a construct
status: hairy
type: task
priority: 3
created: '2026-08-21T22:07:40Z'
parent: sightmap-ba02
tags:
- design
- signals
---

Test the thesis that Clint's app-areas collapse into signals+consumer-fold rather than a new areas: noun. An area = a point signal tagging member activity (area:auth) plus downstream rollup (index vectors, coverage funnel, deviation) keyed on that tag. expect.path/never/requests are consumer assertions or derived signals. Reconcile with SEP-0008 draft; membership currently proposed as view-refs only. OPEN: does anything about areas need to live in the spec at all.

#### 2026-08-22T14:39:00Z

Two emit strategies for area membership from ONE fact: (a) tag-in-place on each member signal (Clint's Signal.Tags union; cheap, no new elements) or (b) mint one span signal per contiguous member run closed by navigate-away until (EX4; nicer for 'did session contain area, over what period'). Rendering can nest intervening signals by time-containment [t0,t1) without stamping them. Both out-of-spec as rendering; spec just emits membership + span.