---
id: sightmap-9a91
title: Emission and triggering shapes
status: dead
type: task
priority: 1
created: '2026-08-21T22:07:40Z'
parent: sightmap-ba02
tags:
- design
- signals
---

Avoid an emission-mode menagerie by admitting only shapes with an unambiguous emission point, each delimited by a POSITIVE delimiter (window or terminal event), never by absence-of-match. Shapes: point (per matching input), count (fires at N-th within window W), sequence (fires at terminal; skip-till subsequence; leftmost/greedy/non-overlapping single pass; no author greedy/lazy knob v1). EXCLUDE open span / run-until-negation -> spans are a downstream consumer fold. area.auth is a POINT signal.

#### 2026-08-22T14:39:00Z

REVISION: spans are admissible after all, IF closed by an explicit positive delimiter (until-binding / terminal / window / session-end). What we reject is the IMPLICIT run-until-any-nonmatch; an until bound into the domain is robust because non-bound inputs are invisible. So area-as-span folds into the sequence shape. Emit strategy (tag-in-place vs mint) defaults by arity: single-input->tag, multi-input->mint-span. See EX1/EX4 in scratch/signals-examples.md.

#### 2026-08-22T15:54:28Z

MODEL SUPERSEDED: 'complete-then-eval' replaced by CONTINUOUS-EVAL + EMIT-ONCE. Evaluate where after every consumed input (+ synthetic tick at within-expiry/session-end); emit first time where is true, then close. No privileged terminal binding: 'fire when X' = where exists X; 'fire at window' = where elapsed. until = abort+segment only. See scratch/signals-examples.md model section.

#### 2026-12-22T21:45:09Z

*yak-tidy-2212 · kind: move · from: hairy · to: dead · thread: ksQQra4Mqt-1RaqlOPxk4d5HZJLOAMg8P5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> dead