---
id: sightmap-5e77.6
title: property extraction can't pierce shadow DOM (extract re-queries live; offline
status: dead
type: bug
priority: 3
created: '2026-08-15T20:00:00Z'
parent: sightmap-5e77
tags:
- toolset
- extract
- shadow-dom
---

Surfaced (and PROVEN) on the 2026-08-15 SFDC re-test. On Lightning, component
MATCHING and `sel-probe` pierce shadow DOM (they use the extracted offline node
model, which carries `tag`/`id`/`classes`/`attrs`), but component PROPERTY
extraction does not: `snapshot`/`observe.Page` re-queries the LIVE DOM to resolve
`extract:` and can't cross `one-appnav`/LWC shadow roots, so custom properties on
shadow-DOM leaves silently don't resolve.

Proof the agent ran: added `probeclass: extract attr=class` to a `NavItem`
(class is unquestionably in the offline `attrs`), snapped → node still rendered
`[NavItem "Home"]` with no `probeclass=`. So the value is present in the offline
model but the live-extraction path drops it.

Consequence: the authoring skill's rule "every child link/button MUST have a
property" is unsatisfiable via extraction for nav / flow / feed / today-tasks /
app-launcher leaves on any shadow-heavy (web-component) app — not just SFDC.
Trap noted: a leaf's built-in AX `value=`/name can look like a successful
extract when it isn't (e.g. `FeedSortButton value="Latest Posts"` is the AX
value, present even against the stub corpus).

## Likely fix direction (confirm against the extract impl)
Resolve attr/class/text properties from the ALREADY-CAPTURED offline node model
(the same `Element.attrs`/`classes`/AX-name the matcher and `sel-probe` use)
instead of a second live re-query. That closes the asymmetry — matching and
extraction would see the same nodes — and makes attr=/class/text extraction work
across shadow. CSS-child (`querySelector`) extracts may still need a live probe;
scope those separately.

Bigger than the other 5e77 toolset items — a real capability gap for the whole
web-component class of apps. Filed under 5e77 per Joel; flag as a candidate
standalone upstream issue when picked up.

---
▸ 2026-08-15 SUBSUMED by [sightmap-9c0f](/sightmap/yaks/9c/sightmap-9c0f.md) / PR #225 (issue #224): the fix generalized

to a shared shadow-piercing resolver across ALL live-DOM ops, not just extraction.
Live-verified — shadow-leaf props now resolve. Keep this yak as the extraction
regression case; the systemic parent is 9c0f.
