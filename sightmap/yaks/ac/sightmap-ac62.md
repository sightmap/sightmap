---
id: sightmap-ac62
title: '''no-view-matched indicator: snapshot silent when a corpus is loaded but no'
status: shorn
type: bug
priority: 2
created: '2026-07-27T03:29:56Z'
tags:
- loudness
- snapshot
- observe
source: https://github.com/sightmap/sightmap/issues/66
---

Plane 0.15.5 eval Phase 5 (auth-gated page). When a corpus is loaded but NO view route matches the current URL (auth bounce to /login, or any unmapped page), snapshot renders the tree with no [View:] header and NO indication nothing matched — looks like a normal headerless snapshot. Missing-corpus IS loud (C19); no-view-matched is silent. Fix: observe/render.go Format should print a clear 'no view matched <url>' line when corpus present (r has components/globals) but r.View==nil. Offline-testable on burrito by navigating to an unmapped path.
