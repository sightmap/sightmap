---
id: sightmap-5cd1
title: Batch minor authoring-skill content gaps (memory shape, route matching, class-selector contradiction)
status: shorn
type: bug
priority: 2
created: '2026-08-25T01:40:35Z'
parent: sightmap-faa7
tags:
- skills
- docs
---

Three smaller, verified authoring-skill content gaps. Batch them - each is a
few lines of skill text.

## (a) `memory:` YAML shape
The skill references `memory:` repeatedly (atlas note, T2 triage, stats counts
it) but NEVER shows its shape. The external agent guessed a list of
`{name, text}` objects first and got `cannot unmarshal !!map into string`. It is
a **list of plain strings**, attachable at file-root (globals), per-view, and
per-component (`spec/v1/schema.md` Memory section, L402-421). Add one example.

## (b) Route matching subsection
The skill only ever says "`**` = any depth". Missing, and surprising in practice:
- `*` matches exactly ONE path segment; `**` matches zero-or-more.
- The matcher decodes `%2F` before route-matching, so a single URL-encoded
  segment (e.g. an fs path encoded as `family%2FJay%2FJay.md`) expands to
  multiple segments - `/app/*/*` then silently "No view matched"; the fix
  (`/app/*/*/**`) is non-obvious.
The spec has a fuller Route-matching section (schema.md L421-459) that is not in
the skill; surface the segment semantics + decoding note there.
NOTE: the `%2F`-decode-before-match behavior is the external agent's EMPIRICAL
observation (grep found no decode in go/{match,route,sel}); confirm the exact
mechanism against the matcher before writing it as normative.

## (c) Reconcile the class-selector contradiction
The skill contradicts itself: Hard Rules (L139-145) says class/id attribute
selectors match fine and to "prefer `.classname`/`#id` when stable", while Step
1a (L481) says flatly "Avoid class selectors (volatile)". Reconcile to: stable,
hand-authored class names are fine; the risk is *generated/hashed* classes
(CSS-modules/hashed builds). Prevents unnecessary data-* churn on apps with
stable classNames.

#### 2026-08-25T18:39:55Z

Shipped in PR #271 (https://github.com/sightmap/sightmap/pull/271), stacked atop #269. Added: memory: shape (list of plain strings, file/view/component), route-matching note (* = one segment, ** = zero-or-more, %2F decoded before matching -> counts as separator; VERIFIED against MatchRoute/routeToRegex + ViewForURL uses url.Parse().Path which is decoded), and class-selector reconciliation. No upstream issue (minor batch). Build/drift clean; DCO signed.