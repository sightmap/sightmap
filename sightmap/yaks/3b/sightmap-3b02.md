---
id: sightmap-3b02
title: Predicate language (regular-over-events)
status: dead
type: task
priority: 1
created: '2026-08-21T22:07:40Z'
parent: sightmap-ba02
tags:
- design
- signals
---

The ~SQL surface: bindings/capture names over inputs, a where clause of typed comparisons over attrs, and explicit output projection (emit.attrs) with aggregation functions (count/first/last/sum/max) over multi-cardinality bindings. Explicit projection, NEVER implicit merge, is what avoids shadowing in derived signals. Regular (single forward pass, DFA-computable) over the event alphabet; derived outputs are typed vocabulary members so they can feed higher strata. OPEN: concrete grammar; operator set per attr type.

#### 2026-08-22T14:39:00Z

match: is an ORDERED binding sequence (confirm). Need: exists/some unary over a binding (EX3/EX6). until: is a completion TRIGGER, kept separate from where (the emit condition) — user's 'where: count>=3 or other' was a bug conflating abort with emit; fix is until:+ exists(decline). Domain = union of all bindings incl until; non-bound inputs invisible (robustness).

#### 2026-08-22T15:54:28Z

Grammar sketch drafted in .yaks/scratch/signals-grammar.md: rule = name/within/match(bindings)/until/where/emit; two pred scopes (binding vs rule); expression language with per-type operator table (needs d1a8 vocabulary to typecheck); aggregates count/first/last/sum/min/max/avg; exists unary; lifecycle preds elapsed/closed/session.ended. Point signals = degenerate single-binding case = SEP-0007 with filter->where. Checked against EX1-6. Open: ordered vs unordered match (lean unordered+.when), glob vs RE2, until-needs-where?, quantified-binding scalar refs require aggregate.

#### 2026-12-22T21:45:09Z

*yak-tidy-2212 · kind: move · from: hairy · to: dead · thread: ksQQra4Mqt-1RaqlOPxk4d5HZJLOAMg8P5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> dead