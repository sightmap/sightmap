---
id: sightmap-ff5c
title: 'iOS V4: keep the real accessibilityIdentifier on wrapped SwiftUI (device/FS id congruence)'
status: dead
type: task
priority: 2
created: '2026-11-17T23:35:28Z'
parent: sightmap-423b
tags:
- ios
- fullstory
- congruence
---

The V4 wrapper rewrites .accessibilityIdentifier(x) to set only FS's id attribute and drops SwiftUI's own, so the simulator accessibility tree loses every Burrito identifier on a wrapped build. Find out whether keeping both is possible and safe, and whether the device and FS trees can then share ids. See the V4 note on [sightmap-423b](/sightmap/yaks/42/sightmap-423b.md).

#### 2026-11-17T23:35:35Z

*delta:iOS Sightmaps · kind: move · from: hairy · to: dead · thread: ksQQ7XXn8LWZS_SVA7rO2UYxbZLOAEE_fZIBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> dead
