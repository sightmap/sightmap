---
id: sightmap-a9e0
title: Property-discriminator via structural predicates (present:/absent:/child-attr) -- structural-identification staging step 2, framed by tool resilience
status: hairy
type: feature
priority: 3
created: '2026-09-07T01:53:27Z'
tags:
- spec
- structural
- resilience
---

Part of the tool-first authoring effort, on identity + selector resilience. Subordinate to / feeds [sightmap-3b57](/sightmap/yaks/3b/sightmap-3b57.md) (multi-match SEP); do NOT duplicate its identity/multi-match scope.

The tool-resilience payoff: address a component by its STABLE STRUCTURE, not a brittle intrinsic id. jetblue's Title field is a hashed-class jb-select whose only stable-ish handles are its child input's autocomplete/name, its 'contains a listbox button' shape, and its .title-field wrapper class -- NOT its label text (which our tools re-derive at query time via FormField[label*=Title i] and which churns across floating-label/i18n variants).

Scope (the low-risk path from the structural-identification design note's staging step 2 (not published) -- property-discrimination as data, NO identity change, NO multi-match):
- exists:Child already ships (presence-as-boolean) -- the partial primitive.
- Extend toward: a component/field carrying a discriminator sourced from a STABLE child structure (child input attr like autocomplete/name; presence of a listbox button), so a query can address it by that stable value instead of label text. Optionally present:/absent: (+ conditional) as the note describes.
- Explicitly OUT of scope here: identity guards, additive multi-match, view-level structural predicates -- those stay with [sightmap-3b57](/sightmap/yaks/3b/sightmap-3b57.md) and the note's staging step 3.

References: the structural-identification design note (not published; property-discriminator simplification; Case B); [sightmap-3b57](/sightmap/yaks/3b/sightmap-3b57.md); [sightmap-d5b0](/sightmap/yaks/d5/sightmap-d5b0.md) (discriminator rule).

#### 2026-09-07T01:54:36Z

Owning thread: identity & selector resilience, under the tool-first authoring effort; pairs with [sightkick-d9b2](https://github.com/sightmap/sightkick/blob/yaks/sightkick/yaks/d9/sightkick-d9b2.md).

#### 2026-09-07T02:54:57Z

STEER: properties-first, SINGULAR matches. Stay scoped to the property-discriminator path (child-attr / presence-as-property) with NO identity-guard or multi-match semantics. Richer structural/additive constructs ([sightmap-3b57](/sightmap/yaks/3b/sightmap-3b57.md)) are deferred to a watch-list pending a uniquely-compelling use-case.

#### 2026-09-07T19:42:03Z

REFRAME (JW steer): structural discrimination should be expressed as a SINGLE selector part using CSS relational pseudo-classes (:has/:not), not a bespoke structural-identification DSL. So most of this yak collapses to (a) offline-matcher parity for :has/:not (now its own yak, the enabler) + (b) existing exists:Child + child-attr extracts. No new identity/multi-match semantics; 3b57 (additive) layers on later if ever. Rescope accordingly.