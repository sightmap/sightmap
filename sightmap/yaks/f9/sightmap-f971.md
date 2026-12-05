---
id: sightmap-f971
title: Document $ref (cross-view component references) in the authoring skill
status: shorn
type: bug
priority: 1
created: '2026-08-25T01:40:34Z'
parent: sightmap-faa7
tags:
- skills
- docs
- authoring
source: https://github.com/sightmap/sightmap/issues/266
---

Add a "$ref" section to the `sightmap-authoring` SKILL teaching cross-view
component references. `$ref` appears NOWHERE in the current skill, yet it is a
fully resolved mechanism (SEP-0002; `spec/v1/schema.md` L97-117; conformance
fixtures 010/011/012).

## What to cover
- Exact spelling and shape: a `components:` entry may be `{ $ref: ComponentName }`
  - a single-key object. It resolves against the NAME of a component defined at
  the root level of some `components:` array (i.e. a global in components.yaml).
- It is genuinely resolved, not loosely accepted:
  - dangling ref hard-errors: `$ref` to an unknown name -> `ref-unresolved`
    (fixture 011); self/circular chains -> `ref-circular` (fixture 012).
  - the wrong spellings the agent tried and their failure modes, as a
    do-not-do note: `ref:` (no $) -> "unknown field" + "component is missing a
    name"; `uses: [Sidebar]` -> "unknown field". Only `$ref` is blessed.
- Editorial guidance (the actual decision an author faces):
  - a genuinely global component (on every authed page) can stay purely global
    in components.yaml; but an explicit `$ref` in a view ATTESTS that the global
    *can* appear there - a machine-checkable manifest of what a view may show.
  - DESIGN INTENT to state plainly: a component listed in a view (or nested
    under one), including a `$ref`, means it *can* be present - NOT that it
    *always* will be. There is currently no way to express "always present". So
    `$ref` is appropriate for components that MAY appear on a view (a rail that's
    usually there, a modal reachable from the page); absence from some captured
    states is expected and fine by design.

## Coverage semantics to document (SHIP)
- **`components.yaml` entries are auto-global even without `$ref`.** A global
  matches every view with no reference, and `$ref`-ing it in addition is
  idempotent (Guide count stays 1 - no double-match, no conflict). So for a
  genuine global, `$ref`'s role is PURELY documentation-of-presence; it is not
  what makes the component match. (Consistent with SEP-0002 + fixture 010 dedup.)

## Coverage EXPECTATION question -> moved to sightmap-7ce2 (do NOT ship here)
The report's finding 3 claimed `$ref`-ing a component into a view makes coverage
flag it `- 0 of N snaps` when absent from that view's captures. That would
CONTRADICT the design intent (a listed/`$ref`'d component means it *can* be
present, not that it *always* is - see above), and the same report's finding 2
was verified false, so it is not confirmed. The behavior investigation + any
tool/skill follow-on lives in [sightmap-7ce2](/sightmap/yaks/7c/sightmap-7ce2.md). PR 1 ships the intent-correct
guidance ONLY and makes no "$ref implies must-be-present" claim.

## Worked example
    views:
      - name: Home
        route: "/"
        components:
          - $ref: Sidebar          # attests Sidebar appears on Home
          - name: Composer
            selector: '.composer'

Confirm with `sightmap validate` (no "unknown field"), `sightmap stats` (the
$ref counts toward the view), and `sightmap search`.

#### 2026-08-25T02:38:41Z

PR1 implemented: added '## Cross-view references ($ref)' to the authoring SKILL (exact spelling, root-name resolution, ref-unresolved/ref-circular, ref:/uses: unknown-field, auto-global + idempotent, and the INTENT-correct semantics: a listed/$ref'd component CAN appear, not always). Coverage-expectation behavior deliberately omitted -> [sightmap-7ce2](/sightmap/yaks/7c/sightmap-7ce2.md). Also added a sightmap-browser note: no > child combinator; ambiguity != no-match. Build+drift clean; uncommitted.

#### 2026-08-25T16:12:30Z

Shipped in PR #268 (https://github.com/sightmap/sightmap/pull/268), Closes #266. $ref coverage-expectation question deferred to [sightmap-7ce2](/sightmap/yaks/7c/sightmap-7ce2.md).