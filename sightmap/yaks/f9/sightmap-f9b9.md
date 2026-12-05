---
id: sightmap-f9b9
title: 'Spec review: ratify intended behavior for spec/impl divergences'
status: shorn
type: task
priority: 2
created: '2026-07-22T14:15:00Z'
tags:
- spec
---

Post-merge, after CLI settles. NOT part of the initial import commits.

- Land SEP-0003 `properties[]`/`extract`/`transform` into spec/v1 schema.json + schema.md
  (Go ships it; schema currently REJECTS it — top priority).
- Verify selector-array semantics: Go comma-joins vs spec "first-match-wins" (conformance fixture).
- Ensure Go validate tolerates spec-only `source`/`dependencies` (yaml.v3 already ignores; confirm fmt preserves).
- Future SEP for experimental Go-only keys: stability, access, url, snapshots.
- Confirm top-level `memory:` + view-scoped `requests` remain spec-only (Subtext-layer), Go tolerant.
- SEP-body hygiene: SEP-0001/0002/0003 rollout sections still reference the removed JS
  ecosystem (@sightmap/mcp, @sightmap/react, @sightmap/plugin, sightmap-js monorepo,
  version pins) + historical sightmap/spec#23 / sightmap-js#90 PR links. Left faithful in
  the import commit (they're point-in-time decision records); reconcile against the Go
  reference impl in a focused SEP-hygiene pass.

#### 2026-07-26T02:17:13Z

Chip's eval enumerated concrete validate/schema divergences to fold into this reconciliation (all validated as real; the CLI's Go loader uses typed structs + yaml so unknown keys are silently ignored, and it does no JSON-schema check): validate ACCEPTS (a) unknown top-level keys like 'macros:' (ajv rejects via additionalProperties:false — and macros.yaml ships in Top Five's repo); (b) a component with no 'selector' (ajv requires it); (c) 'version: 2' (unknown stream — no dispatch, silently OK); (d) unresolved $ref (spec wants 'ref-unresolved'; loader skips silently). Also: duplicate view name across files emits no 'merge-collision-view' warning (conformance fixture 002 expects one); a duplicate global component silently wins and can strip 'title' properties from annotations. Separately: the flagship 'properties:' extension produces corpora the documented ajv CI check rejects (draft extension not in v1 schema) — decide whether to promote properties into v1 or teach the conformance validator about the extension. NOTE: the circular-$ref case is a HANG, filed separately as a P1 bug ([sightmap-a6c1](/sightmap/yaks/a6/sightmap-a6c1.md)), not just divergence.

#### 2026-07-26T15:26:33Z

Per Joel: a SPEC REVIEW to ratify the INTENDED behavior for each divergence is the first step of this yak (not just make impl match today's docs). Decide intended semantics for: unknown top-level keys (reject vs allow vendor namespace), component 'selector' required-ness, version/stream dispatch (what should 'version: 2' do), $ref errors (ref-unresolved + ref-circular — note the circular case is a live HANG, filed as P1 [sightmap-a6c1](/sightmap/yaks/a6/sightmap-a6c1.md)), duplicate-view merge warning (merge-collision-view), and duplicate-component precedence (a later dup with a DEAD selector currently strips a working one's properties — verify + decide precedence). The 'properties: into v1' decision has been pulled out into its own accepted yak. All corpus-side claims now verified directly against the real Top Five .sightmap (macros.yaml + version:1 accepted silently; 6 validate errors reproduced; ViewForURL first-match).

#### 2026-07-26T15:38:01Z

Plane eval corroborates the divergences with a fresh corpus: 5/7 skill-authored files fail the published JSON Schema (properties:/stability:/access:/url: + strict-mode-off typos accepted by CLI); missing version/name/selector accepted; duplicate GLOBAL COMPONENT names get no 'merge-collision-component' warning (add alongside the merge-collision-view case). Note: ':param'->'*' view-route normalization and trailing-slash normalization are being handled in the routing yak [sightmap-5879](/sightmap/yaks/58/sightmap-5879.md), not here.

#### 2026-07-26T16:35:34Z

SPLIT (per Joel): this yak is now ONLY the spec-decision layer — ratify the intended semantics that the strict-validator and SEPs will enforce: unknown-key policy (hard-reject vs a reserved vendor-extension namespace, given properties:/macros:/stability:/access:/url: all appear in real corpora), which fields are required, version/stream dispatch semantics (what 'version: 2' should do), $ref error taxonomy (ref-unresolved/ref-circular), and duplicate view/component merge+precedence semantics (incl. the case where a later dup with a dead selector strips a working one's properties). The concrete ENFORCEMENT work moved to a new loudness yak (strict validate). Feeds the properties SEP ([sightmap-2c50](/sightmap/yaks/2c/sightmap-2c50.md)) and macros SEP ([sightmap-ecc9](/sightmap/yaks/ec/sightmap-ecc9.md)).

#### 2026-07-27T03:31:14Z

Plane 0.15.5 eval C8: add the url: field decision to this review. Today validate accepts url: (and properties/extract/transform), but the published JSON Schema forbids them (additionalProperties:false), and report REQUIRES url:. So a corpus authored per the skill fails schema validation, and one that satisfies report fails the schema. Decide: url: is a spec field (add to schema, per-view) vs tooling-only (drop from report's hard requirement). Coordinates with 2c50 (properties SEP → schema) and 0d1d (report/url:).

#### 2026-07-27T14:56:02Z

DUPLICATE/CONFLICT portion RESOLVED (v0). Ruling: NO runtime decomposition in v0 — one URL→one view, one node→one component; multiple matches are a WARNING, not a feature. (1) Duplicate view NAME: warning, no merge (merge = future SEP). (2) Runtime view conflict: most-specific-wins stays; WARN only when >=2 views match a URL at EQUAL specificity (a real tie); most-specific across different scores is designed, not a conflict. Same-route-string = the static/offline subset. (3) Components namespaced: only GLOBAL name collisions warn; scoped same-name reuse is fine. (4) Runtime component conflict: WARN when one DOM node is directly matched (T1) by >=2 DISTINCT component names; same name across many nodes is normal. (5) REQUESTS exempt: spec already says requests are 'all matches apply' (multi-match by design) — do NOT add conflict warnings to requests. Severity: warnings print + exit 0 (ok:true); errors (missing-required, unresolved/circular ref) exit 1; future --strict treats warnings as errors. Static warnings -> validate; runtime warnings -> snapshot/observe. This unblocks the validate diagnostics/severity model ({ok, diagnostics:[{code,severity}]}, matching conformance 002/012), then fd94 (static) + c5ad + observe-side runtime warnings.

#### 2026-07-27T15:24:37Z

Q3 REFINEMENT (review): keep most-specific-wins as the RESOLUTION, but the specificity model / route-override is treated as UNRATIFIED — we're not confident it was an intentional design decision vs. an accidental foot-gun. For now WARN on genuine ambiguity (>=2 views matching a URL at equal top specificity); the warning is PROVISIONAL. The multi-match SEP ([sightmap-3b57](/sightmap/yaks/3b/sightmap-3b57.md)) must decide what route specificity/override is actually for (e.g. is '/docs fallback + /docs/thing override' an intended feature?), which may reclassify or broaden these warnings.

#### 2026-07-27T15:24:37Z

Q5 REFINEMENT (review): keep requests 'all matches apply' as-is, but note this was also a local decision made without whole-design consideration. The requests multi-match model must be resolved HOLISTICALLY with the views/components decomposition question in the SEP ([sightmap-3b57](/sightmap/yaks/3b/sightmap-3b57.md)), not kept as a settled one-off.

#### 2026-07-27T18:11:18Z

GRAB-BAG RESOLVED — ready to close once #78/#79 merge. Items: (1) duplicate semantics → decided + shipped (#71 static warnings, #73 runtime warnings). (2) url spec-field decision → shipped (#77). (3) properties in schema → shipped (#75, SEP-0003 accepted). (4) stability blessed + access/snapshots reserved-non-normative → #78 (9b01). (5) unknown-field policy = WARN (not hard-reject; reserved/recognized fields exempt) → #79 (c5ad part 2). No open f9b9 items remain after #78/#79.

#### 2026-07-31T21:31:47Z

Divergence RESOLVED (PR #124): route ** globstar semantics ratified to the standard glob convention — a whole '**' segment matches zero-or-more segments (so /admin/** matches /admin per the spec), and a glued '**' (e.g. /foo**) is a regular single-segment *. Spec text + impl (routeToRegex) + tests updated. Other f9b9 items remain.