---
id: sightmap-094b
title: 'Probe: read the SwiftUI view graph with Mirror (fix @Query crash)'
status: shorn
type: task
priority: 3
created: '2026-12-02T19:46:44Z'
parent: sightmap-0b71
tags:
- ios
- probe
source: https://fullstory.atlassian.net/browse/FSNEXT-769
prs:
- https://github.com/sightmap/sightmap/pull/568
---

#### 2026-12-02T19:46:56Z

*delta:iOS-Sightmaps*

Draft sightmap#568 (proj/probe-mirror, base #532's feat/device-probe), commit 2825374. graph.swift walks _ViewDebug.Data with Mirror, emits makeViewDebugData's JSON shape; Go unchanged. Verified: go test ./..., doctor builds from empty cache, TestE2E pass (135 s), 3 @Query repros survive via device --probe, snapshots identical to JSON path on Burrito 5 screens + SimSample Catalog; Catalog dump 1.1 s vs 4.0 s. Gotcha hit while testing: an experiment had left SIGHTMAP_PROBE_GRAPH in the simulator's launchd env (simctl spawn launchctl), inherited by every launch until reboot; also two November device daemons (bin/522, bin/532) were still running and were killed.

#### 2026-12-02T19:46:57Z

*delta:iOS-Sightmaps · kind: move · from: hairy · to: shorn · thread: ksQQ7XXn8LWZS_SVA7rO2UYxbZLOAEE_fZIBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shorn
