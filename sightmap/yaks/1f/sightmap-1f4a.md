---
id: sightmap-1f4a
title: Snapshot does not descend into (even same-origin) iframes — embedded content invisible
status: shorn
type: bug
priority: 2
created: '2026-08-18T19:00:00Z'
tags:
- observe
- snapshot
- iframes
---

The observe/snapshot layer never traverses into child frames, so an entire
embedded region is invisible to authoring — the author can name the `<iframe>`
element but nothing inside it.

## Ground truth (SFDC Home, 2026-08-18)
Shadow-piercing `browser eval` found exactly one iframe on Home:
- src `https://fullstory.lightning.force.com/desktopDashboards/dashboardApp.app?dashboardId=…`
- title "dashboard", 842x798 — the big "Accounting Dashboard" card
- **`sameOrigin: true`**, `contentDocument` reachable, **730 inner elements**

So this is NOT a cross-origin hard wall (cf. 4d6c's native-`<select>` case) — the
frame is same-origin and fully reachable via CDP; we simply don't walk child
frame trees when building the snapshot. run-5's corpus modelled it only as
`DashboardIframe: iframe` (a leaf), confirming the boundary.

## Fix direction
CDP models iframes as separate frame trees. The snapshot builder needs to
enumerate child frames (Page.getFrameTree / DOM.getFrameOwner → content document
node) and recurse the DOM/AX walk into same-origin frames, stitching the subtree
under the owning `<iframe>` node. Cross-origin frames stay opaque (document as a
known limitation, like native selects).

## Open design question (needs a steer)
730 els in one dashboard frame would balloon snapshot size and the coverage
denominator. Options: descend by default; opt-in `--frames` flag; or descend but
depth/size-cap per frame. Lean: descend same-origin by default but cap, since an
invisible 730-element region is a worse failure than a big snapshot.

Related: 4d6c (portal/overlay snapshot blindness — same "observe layer is blind
to a region" family, different mechanism).

---
▸ 2026-08-18 FILED upstream: https://github.com/sightmap/sightmap/issues/252

---
▸ 2026-11-14T02:12:17Z [voyager-design]

Picked up together with [sightmap-a672](/sightmap/yaks/a6/sightmap-a672.md) (cross-origin OOPIF frames, from Kite's MCP Apps widgets). a672 covers both: same-origin descent (this yak) and OOPIF via per-target CDP sessions — so 'cross-origin stays opaque' is no longer the plan. Size steer: descend by default with a per-frame cap (Joel to confirm in the PR).

---
▸ 2026-11-16T17:48:20Z [voyager-design]

Landed in sightmap #552 (e8ca559 on main): snapshots and interactions inside same-origin, cross-origin (OOPIF) and nested iframes.

---
▸ 2026-11-16T17:48:20Z [voyager-design]
kind: move
from: hairy
to: shorn
thread: ksQQHiRelO5QRkC1fvHa0bKeApLOAFtemZIBxBCA0aLJyrhJPreUvVwLftHG
---

moved: hairy -> shorn
