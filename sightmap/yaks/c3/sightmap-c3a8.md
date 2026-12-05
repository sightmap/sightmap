---
id: sightmap-c3a8
title: Restructure the Go library for downstream consumers
status: shorn
type: feature
priority: 1
created: '2026-08-11T00:24:25Z'
tags:
- architecture
- library-surface
source: https://github.com/sightmap/sightmap/issues/189
---

Get `github.com/sightmap/sightmap/go` into a clean, coherent state for external
consumers (downstream tree producers and third parties) BEFORE it has real consumers —
there are ~zero today, so the disruptive reorg is nearly free now and never
cheaper. Independent of the runtime-matching umbrella ([sightmap-b7e2](/sightmap/yaks/b7/sightmap-b7e2.md)), which
later depends on this landing clean.

## Target shape (names deliberately conservative to bound churn)

```
sightmap   THE model — all vocabulary, tool-free, near-leaf:
           corpus defs · observed records (DOM/Request/Message) · match results
           · PropertyValue · SelectorPart. Absorbs comps + the def/result types
           now in match + the observed records lifted out of browser.
match      THE engines: selector matching primitive · component NFA · request
           matcher · message matcher · view(URL) matcher.        [-> sightmap]
browser    the CDP tool (NAME KEPT); extraction/normalization made reusable
           WITHOUT the CDP driver (the downstream-reuse case).        [-> sightmap, match]
render     formatting.                                           [-> sightmap]
cmd/sightmap  CLI (name kept; compquery stays here for now).
```

Consumer story: **`sightmap` for every type, `match` for every engine** — a
consumer with its own capture never imports the CDP tool.

## Naming model

`...Def` = a spec the library matches/checks an observed instance against.
Observed records are bare; results are `...Match`; extraction *outputs* are a
shared, typed `PropertyValue`.

| Def | Observed | Result |
|---|---|---|
| ComponentDef | ComponentNode | ComponentMatch |
| RequestDef | Request (lifted from browser) | RequestMatch |
| MessageDef | Message (lifted from browser) | MessageMatch |
| ViewDef | page URL | ViewMatch |
| ComponentPropertyDef / RequestPropertyDef | — | shared PropertyValue |
| PayloadDef -> hierarchical FieldDef | payload/headers | folds into RequestMatch |

Throughline: raw observed object -> structured, typed result, consistent across
components (DOM snapshot) and requests (network -> structured response).

## Resolved layering decisions (2026-08-11)

- Model package is named **`sightmap`**, not `model` (most-imported; avoids
  local-name collisions with other packages). No rename churn.
- `SelectorPart` (model data) lives in the `sightmap` model package.
- `compquery` STAYS in `cmd/sightmap` until there's a concrete plan for
  component-query-based refs inside a sightmap — don't promote a public type we
  might have to move back.
- Keep names `browser`, `match`, `cmd/sightmap` to bound PR size.

## Resolved layering knots (2026-08-11)

- **Everything model+loader goes in `sightmap`, and `comps` + `sel` fold in
  too.** `SelectorPart` is model data (the observed tree embeds it via
  `ComponentNode.Selector`, and `extract` builds it), and `sightmap`'s own
  lint/validate already call `sel.ParseSightmapSelector` -- the exact edge that
  would cycle once `SelectorPart` lives in the model. Both are effective leaves
  (`comps` imports nothing; `sel` imports only `comps`), so folding them in makes
  `sightmap` a self-contained leaf: types + loader + validate + the ATOMIC
  selector parse/match primitive. `match` keeps only the COMPOSED NFA engine on
  top. Primitive-in-model, engine-in-`match` -- that line removes the cycle, and
  it is one import for every load/parse/validate/type use.
- **Route predicates (ViewForURL / RequestsForURL / MatchRoute) stay as trivial
  `Corpus` methods** on the model (Family-B flat matching), not the engine layer.

## Selector modeling (resolved 2026-08-11)

Split `SelectorPart`'s double-duty, aligned to the CSS Selectors spec. Chains are
RETAINED -- component selectors still support descendant/child combinators (the
earlier "single-compound-per-component" idea is dropped).

- `Element` -- an observed element's identity (Tag/Id/Classes/Attrs), the matcher
  SUBJECT. Named struct on `ComponentNode.Element`, kept nil-able for virtual
  nodes (alloc cost negligible at these scales; nil = "no DOM element" is a
  useful signal). Carries NO predicate fields.
- `SelectorPart` -- KEPT as-is (matches the downstream consumers' code; `CompoundSelector` was
  judged too verbose). Still the compound pattern (attr-operators, :not/:is/:has).
- `ParsedSelector` -- KEPT as-is (the complex selector: compounds + combinators).
- Matcher signature becomes `Matches(el *Element, rule *SelectorPart) bool` --
  honest about subject vs pattern; an `Element` structurally can't hold a :not().
- The `ComponentNode.selector` json key -> `element` in the same pass (contained
  to this library + probe.js).

Observed-side split (Element on ComponentNode + probe.js key) lands in .2; the
pattern types (SelectorPart/ParsedSelector, names KEPT) fold into the model in .3.

Tracked upstream as GH #189.

---
▸ 2026-08-11 .6 (hierarchical FieldDef/PayloadDef shape model) PEELED OUT of the herd to standalone [sightmap-f4a2](/sightmap/yaks/f4/sightmap-f4a2.md) (deferred; needs a SEP + team discussion). Joel removing it from GH #189. Herd now: .1-.4 shorn, .5 remaining.

---
▸ 2026-08-11 STACK COMPLETE (implementation). All slices done + PR'd; .6 peeled.

Open PR stack (bottom-up), each green (build/vet/test + conformance + examples + gofmt):
  #193 model-renames        -> main            (.3 s1+s2: edge flip + Def renames)
  #194 fold-comps-sel       -> #193            (.3 s3: fold comps+sel; sightmap = leaf)
  #195 matcher-api          -> #194            (.4: collapse NFA doors into one Matcher)
  #196 property-value       -> #195            (.5: structured PropertyValue on the match)
(#190, #191 already merged to main.)
Leaving this umbrella in shaving until the stack merges. Then shear.
Deferred/peeled: [sightmap-f4a2](/sightmap/yaks/f4/sightmap-f4a2.md) (.6 FieldDef/PayloadDef shape SEP), [sightmap-8b0a](/sightmap/yaks/8b/sightmap-8b0a.md)
(transform-vocab rethink). Runtime side stays under [sightmap-b7e2](/sightmap/yaks/b7/sightmap-b7e2.md) (#170).

---
▸ 2026-08-12 SHORN. Full stack merged to main (#190, #191, #193, #194, #195, #196).

Library is in the target shape: sightmap = self-contained leaf (all vocabulary +
loader + validate + atomic selector primitive); match = engine (one Matcher API);
browser = CDP tool with observed records lifted into sightmap. All children .1-.5
shorn; .6 peeled to [sightmap-f4a2](/sightmap/yaks/f4/sightmap-f4a2.md) (deferred, needs SEP). GH #189 ready to close
(its remaining scope all landed; .6 removed from its description). Deferred spinoffs:
f4a2 (payload-shape SEP), 8b0a (transform-vocab rethink).
