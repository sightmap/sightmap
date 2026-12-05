---
id: sightmap-c3a8.1
title: Design note + naming/layering conventions (no code; blocks the herd)
status: shorn
type: task
priority: 1
created: '2026-08-11T00:24:25Z'
parent: sightmap-c3a8
tags:
- architecture
---

The no-code artifact that unblocks the rest. Write the library-architecture
design note (package responsibilities, the noun/verb/tool split, the naming
model, the observed-record lift) so it can circulate with the consumer/team
before any code moves. Frame it consumer-agnostic (good library state), not
Subtext-specific.

Records the two resolved knots (2026-08-11) rather than posing them:

1. **Model+loader+`comps`+`sel` all live in `sightmap`.** `SelectorPart` is
   model data (observed tree embeds it; `extract` builds it) and lint/validate
   already parse selectors via `sel`, so keeping `sel`/`comps` separate would
   cycle (`sightmap -> sel -> sightmap`) the moment `SelectorPart` joins the
   model. Folding both in (both are effective leaves) makes `sightmap` a
   self-contained leaf = types + loader + validate + the ATOMIC selector
   parse/match primitive; `match` holds only the composed NFA engine. One import
   for all load/parse/validate/type uses.
2. **Route predicates stay as trivial `Corpus` methods** on the model, not the
   engine layer.

Remaining job here is to WRITE the note (consumer-agnostic: good library state,
not Subtext-specific), covering package responsibilities, the noun/verb/tool
split, the naming model, and the observed-record lift. Seeds the upstream GH
issue text. Candidate homes: a standalone doc in the sightmap repo, and/or a
section appended to the subtext unification-plan doc.

#### 2026-08-11T13:19:03Z

Filed the upstream issue: GH #189 ("Restructure the reference Go library for
downstream consumers") — consumer-agnostic framing (no Subtext specifics, no yak
refs), stamped as the umbrella's source. It captures intent (layering, naming
model, selector split, sequencing); the herd carries the granular detail.

All design decisions are now locked and recorded across the herd:
- Layering: sightmap (model leaf, absorbs comps+sel) / match (engines) / browser
  (CDP tool) / render / cmd. Engine depends on model.
- Naming: ...Def specs, bare observed records, ...Match results, per-entity
  ...PropertyDef -> shared typed output.
- Selector: Element (observed) vs CompoundSelector/Selector (pattern); chains
  RETAINED; ComponentNode.selector json -> element.
- Route predicates stay Corpus methods.

OPEN: does a separate standalone design doc still add value, or do #189 + the
herd suffice? Leaning: they suffice — skip the extra doc unless a reviewer wants
it. Confirm with Joel, then this yak is shorn.

#### 2026-08-11T13:19:03Z

SHORN. Decision: no standalone design doc -- GH #189 + the herd capture intent
and detail; a historical record of the reasoning stops mattering once the
refactor lands. Also locked: KEEP `SelectorPart` (don't rename to
`CompoundSelector`) -- matches the downstream consumers' code and is less verbose. Only the
observed `Element` split proceeds on the selector front.