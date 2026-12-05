---
id: sightmap-c642.5
title: Extract coverage library (T1/T2/T3, parentMap, orphan slots, annotation gaps,
status: shorn
type: task
priority: 2
created: '2026-07-24T21:12:33Z'
parent: sightmap-c642
depends_on:
- sightmap-c642.4
---

Pull the coverage machinery out of cmd_snapshot.go / cmd_coverage*.go into a new `coverage` package: pure functions over a comps tree + matches (T1/T2/T3 tiers, buildParentMap, orphanSlotKey, annotation gaps, T2/T3 trace). No CLI, no browser. Entrypoint: coverage.Score(root, matches, opts) -> Coverage.
Consumers: snapshot, capture, coverage, multi-coverage, report, and gap (via observe+coverage). Biggest dedup win; do it first among the extractions.
