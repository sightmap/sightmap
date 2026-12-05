---
id: sightmap-c642.6
title: Extract capture / view-set library (sets, paths, novelty gate, prune)
status: shorn
type: task
priority: 2
created: '2026-07-24T21:12:34Z'
parent: sightmap-c642
depends_on:
- sightmap-c642.4
- sightmap-c642.5
- sightmap-c642.3
---

Move snapshot_sets.go, snapshot_paths.go, cmd_snapshot_novelty.go, cmd_snapshot_prune.go into a capture/snapset package with a clean API. Depends on the coverage lib (novelty is defined in coverage terms) and the snapshot/capture split.
