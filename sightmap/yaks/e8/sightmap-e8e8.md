---
id: sightmap-e8e8
title: Window and session model
status: dead
type: task
priority: 2
created: '2026-08-21T22:07:40Z'
parent: sightmap-ba02
tags:
- design
- signals
---

Input sequence = a session = finite, TOTALLY-ORDERED sequence of primitive input signals. ms timestamps do not give a total order (ties inevitable), so the input model needs an explicit monotonic ordinal as tiebreak or two SDKs disagree on sequence matches. Only layer-0 primitives enter the base sequence; derived signals computed from it, slotted into higher strata (their when = accepting input by default). Stratification (layer N from <=N-1, acyclic) = termination guarantee. Session boundary defined by consumer.

#### 2026-08-22T14:39:00Z

Completion trigger = first of {terminal binding, until binding, within-window close, session end}. Complex signals carry span [t0,t1); open q whether logical when = span-end or completion instant (EX4: 9 vs 12). Early-fire (emit before window close) is only sound when where is MONOTONE (EX5 count>=3); otherwise defer to completion. v1: emit at completion.

#### 2026-08-22T15:54:28Z

Need lifecycle predicates in where: elapsed/closed (and maybe session.ended) — required for bounded absence (EX6: elapsed and not exists success) and final-count (EX5: elapsed and count>=3). Without elapsed, absence misfires at t0. Confirmed: minted span logical when = span-end not completion instant (EX4: 9 not 12).

#### 2026-12-22T21:45:09Z

*yak-tidy-2212 · kind: move · from: hairy · to: dead · thread: ksQQra4Mqt-1RaqlOPxk4d5HZJLOAMg8P5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> dead