---
id: sightmap-267f
title: 'device probe: extract text the way the capture records it'
status: shorn
type: task
priority: 3
created: '2026-11-20T20:19:29Z'
parent: sightmap-0fdb
depends_on:
- sightmap-91b1
tags:
- ios
- probe
- text
- jira
source: https://fullstory.atlassian.net/browse/FSNEXT-767
---

Text hook, `device` side, so both ends extract text the same way. The probe gets text from AX labels; lidar will get it from draw ops (sibling yak). Investigate extracting text in the probe from the same draw ops / CGDrawingLayer content (or the SwiftUI graph's Text values, which the probe already decodes), so a corpus that keys on text matches on both ends. Compare against AX labels: where do they differ (truncation, hidden decorations, fused labels)?
General rule we are working to: avoid text as a hook, but make it identical where we must use it.

#### 2026-11-25T21:01:19Z

*delta:iOS-Sightmaps*

Retired to Jira, 2026-11-25: FSNEXT-767 (https://fullstory.atlassian.net/browse/FSNEXT-767), under epic FSNEXT-767, which the team now owns. Text has no ticket of its own; see [sightmap-c96e](/sightmap/yaks/c9/sightmap-c96e.md). Plan and findings: /doks/topics/ios-device-lidar-alignment.md. Further work is tracked in Jira, not here.

#### 2026-11-25T21:01:25Z

*delta:iOS-Sightmaps · kind: move · from: hairy · to: shorn · thread: ksQQ7XXn8LWZS_SVA7rO2UYxbZLOAEE_fZIBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shorn
