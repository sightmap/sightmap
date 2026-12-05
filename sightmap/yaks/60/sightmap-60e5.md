---
id: sightmap-60e5
title: 'iOS V4: account.switch.* ids missing from FS even with lidar + SDK patches'
status: shorn
type: task
priority: 3
created: '2026-11-17T23:35:20Z'
parent: sightmap-423b
tags:
- ios
- fullstory
---

The SDK tags the layers (probe decodes id=account.switch.pickupReminders) but they never reach the FS tree. They wrap a Toggle -> UIKitPlatformViewHost -> UISwitch subtree with identical frames. Find which layer drops them (SDK scan vs lidar).

#### 2026-11-17T23:38:17Z

*delta:iOS Sightmaps · kind: move · from: hairy · to: shaving · thread: ksQQ7XXn8LWZS_SVA7rO2UYxbZLOAEE_fZIBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-11-17T23:47:42Z

*delta:iOS Sightmaps*

Cause found: lidar, not the SDK. The SDK tags and emits the account.switch.* layers; comptree drops them in mergeRedundantChild, which folds a node into its only child when both have the same role (here both "switch": the id-tagged swiftui wrapper over the Toggle). The earlier comptree.convert change kept the id node from collapsing there but not from this later fold.

Probe: making every swiftui node "named" brought the two switch ids back (probe build: both present), so the SDK output was fine.

Fix (local, mn joel/ios-sightmaps, EXPERIMENT): in mergeRedundantChild, if the two nodes' SwiftUI selector ids differ, keep the one that has an id and never fold two differently named nodes. Scoped to tag swiftui; comps/comptree goldens unchanged, tests pass. (An unscoped version changed 4 goldens.)

Result on Burrito wrapped build (V4 + wrapper-keeps-id + lidar change + SDK text patch), 5 screens: ids 41/41 reach FS (a cart sample at 37s was just before navigation settled; 39s+ has all three), device text 59-61/63. Account screen now 15/15.

#### 2026-11-17T23:47:44Z

*delta:iOS Sightmaps · kind: move · from: shaving · to: shorn · thread: ksQQ7XXn8LWZS_SVA7rO2UYxbZLOAEE_fZIBxBCA0aLJyrhJPreUvVwLftHG*

moved: shaving -> shorn
