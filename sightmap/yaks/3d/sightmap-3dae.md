---
id: sightmap-3dae
title: Absence and negation
status: hairy
type: task
priority: 2
created: '2026-08-21T22:07:40Z'
parent: sightmap-ba02
tags:
- design
- signals
---

Two tiers. Bounded not-followed-by (A then no B within W, fires at W-expiry) is single-pass and terminating: admissible in v1, covers most friction_signals. Unbounded/session-scope absence (X never happened) needs a boundary; cleanest is a synthetic session-end primitive so never-X becomes an ordinary sequence with session-end as terminal, and expect.never stays a consumer assertion. Keep DISTINCT from per-input predicate negation (safe). OPEN: do we ship session-end; does bounded absence make v1.
