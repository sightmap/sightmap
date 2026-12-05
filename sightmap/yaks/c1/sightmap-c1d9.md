---
id: sightmap-c1d9
title: snapshot --coverage prints no [Coverage] line when a view matches but has zero
status: shorn
type: bug
priority: 2
created: '2026-07-27T03:30:38Z'
tags:
- snapshot
---

Plane 0.15.5 eval Phase 3 misc. observe/render.go Format gates [Coverage] on r.Matches != nil; a matched view with zero components (and no globals) -> MatchTree returns nil -> no [Coverage] line at all, so the documented bootstrap ('make a view file, run snapshot --coverage') shows nothing to iterate on. Fix: when a view matched (r.View != nil) always print a [Coverage] line (all-orphans / 0), even with zero matches. Offline-testable on burrito with a components-less view. Local-only (small).
