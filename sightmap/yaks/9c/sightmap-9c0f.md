---
id: sightmap-9c0f
title: Formalize selector-through-shadow semantics (spec) + unify shadow-blind live-DOM
status: shorn
type: feature
priority: 2
created: '2026-08-15T20:30:00Z'
tags:
- spec
- toolset
- shadow-dom
- selectors
source: https://github.com/sightmap/sightmap/issues/224
---

Prompted by the SFDC shadow-DOM findings (5e77.6). The deeper issue: sightmap's
selector behavior around shadow DOM is real but UNFORMALIZED, and the tools that
consume selectors are inconsistent about it. Standard CSS cannot cross shadow
boundaries (`>>>`/`/deep/` removed; `::part()`/`::slotted()` narrow), so any
ability to address shadow content is a deliberate divergence we've backed into
implicitly.

## Root cause (single, systemic)
- CAPTURE is shadow-aware: `probe.js` walks `node.shadowRoot`; `extract/build.go`
  flattens shadow roots in as ordinary children. So the captured tree INCLUDES
  shadow content, and each node is stamped `data-sightmap-id` (even in shadow).
- OFFLINE matching runs selector-parts against that flattened tree → it PIERCES
  shadow (matching, `sel-probe` offline, coverage).
- Every LIVE-DOM lookup re-finds nodes with `document.querySelector(
  '[data-sightmap-id=…]')` (or a raw selector) → CANNOT cross shadow, so it
  silently fails for shadow nodes even though the attribute is there.

## Audit — selector-consuming surface × shadow behavior
| Path | Live lookup | Pierces? | Status |
|---|---|---|---|
| matcher / snapshot / coverage / capture | offline flattened tree | YES | baseline (correct) |
| `sel-probe` offline count | offline tree | YES | correct |
| `sel-probe` live count | `document.querySelectorAll` | NO | divergence is EXPECTED; warning misattributes cause (says placeholder/SVG) |
| property extraction (`observe/properties.go`) | `querySelector([data-sightmap-id]) \|\| querySelector(sel)` | NO | **5e77.6** — can't extract from shadow leaves |
| interaction click/fill/hover/value (`browser/actions.go`, `ResolveBySightmapID`) | `querySelector([data-sightmap-id])` | NO | **BROKEN on shadow nodes** (code-level inference; not yet live-verified) |
| `bounds --selector`, `screenshot --selector` | `document.querySelectorAll` | NO | shadow node not locatable |
| `gap`/`suggest` live scan | `document.querySelectorAll` | NO | a11e.2 (light-DOM only) |
| extract sub-selector `exists:`/CSS child | `element.querySelector` | NO (into element's own shadow) | edge gap; spec defines it as live querySelector |

## Two deliverables
1. **Spec (this yak's first half).** Formalize the selector/tree model in
   `spec/v1/schema.md`: a sightmap selector matches the captured component tree,
   a FLATTENED representation that inlines shadow subtrees as ordinary children;
   therefore selectors match ACROSS shadow boundaries with no special syntax, a
   deliberate divergence from live `document.querySelector`. Define combinator
   semantics over the flattened tree, and reconcile the extraction sub-selector
   wording (currently implies live no-pierce querySelector). Decide schema.md
   clarification vs SEP (documents existing behavior, but it's matching
   semantics — likely wants at least a substantial normative section).
2. **Tools (unify).** Replace the naive `document.querySelector('[data-sightmap-id
   =…]')` live lookup with a SHARED shadow-piercing resolver (recursively walk
   `document` + all `shadowRoots`), adopted by extraction + interaction + bounds
   + value-read. Since stamping is already shadow-aware, this fixes 5e77.6 AND
   interaction-on-shadow AND bounds in one stroke, aligning live ops with the
   offline matcher. (Alternative: resolve via captured CDP `BackendNodeID` through
   CDP node handles — more robust, bigger change; we DO capture BackendNodeID.)
   Fix the `sel-probe` divergence-warning wording to name shadow as the expected
   cause. Supersedes 5e77.6 as the systemic parent (keep 5e77.6 as the extraction
   instance / regression case).

Sequence: formalize the spec model first (it decides what "correct" means for the
tools), then unify the live-resolution path.

---
▸ 2026-08-15 DONE (mostly) — PR #225 / issue #224, branch

`fix/selectors-through-shadow` (off main, pushed, minor changeset). Delivered
BOTH halves in one PR:
- Spec: `schema.md` Selector-semantics shadow paragraph + reconciled the
  `exists:`/sub-selector extract rows.
- Tools: shared `browser.DeepQueryJS` (`__smDeepQuery`/`__smDeepQueryAll`, walks
  document + all shadowRoots) adopted by property extraction, interaction
  (ResolveBySightmapID / click locator / click-by-selector / value / scroll /
  wait-for), bounds, sel-probe (live count + listing + retry), and
  suggest/discover scans.
Live-verified on SFDC: shadow-tree leaves (NavItem/NavItemMenuButton/FlowInput)
now extract props that were bare before. Full test suite + vet + gofmt green.
5e77.6 (extraction instance) is SUBSUMED by this — keep as the regression case.

DEFERRED (follow-up, noted in the PR): the extension overlay
(`content.js`/`resolver.js`) resolves its target element directly (already
shadow-aware) but its `exists:`/sub-selector paths are still light-DOM only. That
separate in-browser runtime has DUPLICATED extraction JS (also mirrored in
observe/properties.go) — bring it to parity together with de-duplicating that JS.
Also still open here: the sel-probe divergence-warning wording is now moot for
shadow (live pierces too) but could still name shadow as a cause for any residual
genuine model-gap divergence.

---
▸ 2026-08-18T15:13:01Z

Shorn: both halves shipped in PR #225 (merged; issue #224 closed) — spec shadow-selector formalization + shared DeepQueryJS shadow-piercing resolver across extraction/interaction/bounds/sel-probe. DEFERRED extension-overlay parity spun out to a fresh yak (below).
