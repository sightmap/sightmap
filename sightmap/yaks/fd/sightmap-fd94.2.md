---
id: sightmap-fd94.2
title: '''merge-collision warnings: duplicate view name + duplicate global component'
status: shorn
type: bug
priority: 2
created: '2026-07-27T03:30:09Z'
parent: sightmap-fd94
tags:
- corpus
source: https://github.com/sightmap/sightmap/issues/65
---

Plane 0.15.5 eval Phase 5. Duplicate view name (different route) and duplicate global component name (different selector) are accepted with no merge-collision warning, though spec says SHOULD warn and conformance fixture 002 defines merge-collision-view. Fix: emit merge-collision warnings in validate for dup view names and dup global component names. Public: sightmap/sightmap#65.
