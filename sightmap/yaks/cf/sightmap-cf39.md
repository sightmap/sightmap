---
id: sightmap-cf39
title: 'Tooling: detect same-selector components across views and suggest promotion to global'
status: hairy
type: feature
priority: 3
created: '2026-09-02T04:57:42Z'
parent: sightmap-5a89
tags:
- authoring
- toolset
---

Mapping jetblue's booking funnel (SelectFlights/Cart/Checkout) I repeatedly hand-promoted shared booking components (BookingHeader/Footer/Toolbar, TripSummary, SelectedFlightSummary, PriceSummary) from view-scoped to global — each promotion is manual cut/paste across files, and I only noticed the need after the same chrome orphaned on a 2nd/3rd view. multi-coverage surfaces cross-page component candidates but doesn't act. Proposal: a lint/suggest pass that detects components with IDENTICAL selectors declared in >=2 views (or the same orphan selector recurring across view captures) and suggests promoting to components.yaml — the automation of Phase-2 promotion. Complements the multi-match SEP ([sightmap-3b57](/sightmap/yaks/3b/sightmap-3b57.md)): until route-scoped globals exist, promotion-with-marketing-noise is the workaround, and tooling should at least point at it.
