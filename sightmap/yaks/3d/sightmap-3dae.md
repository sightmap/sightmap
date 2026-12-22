---
id: sightmap-3dae
title: Absence and negation
status: dead
type: task
priority: 2
created: '2026-08-21T22:07:40Z'
parent: sightmap-ba02
tags:
- design
- signals
---

Two tiers. Bounded not-followed-by (A then no B within W, fires at W-expiry) is single-pass and terminating: admissible in v1, covers most friction_signals. Unbounded/session-scope absence (X never happened) needs a boundary; cleanest is a synthetic session-end primitive so never-X becomes an ordinary sequence with session-end as terminal, and expect.never stays a consumer assertion. Keep DISTINCT from per-input predicate negation (safe). OPEN: do we ship session-end; does bounded absence make v1.

#### 2026-12-22T21:45:09Z

*yak-tidy-2212 · kind: move · from: hairy · to: dead · thread: ksQQra4Mqt-1RaqlOPxk4d5HZJLOAMg8P5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> dead
