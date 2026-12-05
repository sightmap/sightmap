---
id: sightmap-7e6a
title: 'iOS V4: keep the real accessibilityIdentifier on wrapped SwiftUI (device/FS id congruence)'
status: shorn
type: task
priority: 2
created: '2026-11-17T23:35:19Z'
parent: sightmap-423b
tags:
- ios
- fullstory
- congruence
---

The V4 wrapper (FullStorySwiftUIWrapper, generated FSSwiftUISelectors) rewrites .accessibilityIdentifier(x) to set only FS's id attribute and drops SwiftUI's own, so the simulator accessibility tree loses every Burrito identifier on a wrapped build. Find out whether keeping both is possible and safe, and whether the device and FS trees can then share ids. See the V4 note on [sightmap-423b](/sightmap/yaks/42/sightmap-423b.md).

#### 2026-11-17T23:35:36Z

*delta:iOS Sightmaps · kind: move · from: hairy · to: shaving · thread: ksQQ7XXn8LWZS_SVA7rO2UYxbZLOAEE_fZIBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-11-17T23:38:14Z

*delta:iOS Sightmaps*

Result: the wrapper CAN keep SwiftUI's own identifier. Patched the generated FSSwiftUISelectors accessibilityIdentifier proxies (both overloads) to call the original `.accessibilityIdentifier(...)` and then FS's `fsSetAttribute(id)`. Only the generated file was edited (local copy, v4/FSLocal); not yet in ViewWrapperGenerator.

Burrito wrapped build (V4, master wrapper, local patched SDK + lidar change), 5 screens:
- device accessibility tree: 41/41 Burrito identifiers present again (was 0 SwiftUI ids on the unpatched wrap). `sightmap device click menu.cart` works on the wrapped build.
- FS snapshot: 39/41 ids reach FS (the 2 missing are account.switch.*, see [sightmap-60e5](/sightmap/yaks/60/sightmap-60e5.md)), text 61/63.
- So device and FS trees now share the same id set on Burrito: congruence on ids is achievable.

To land: change ViewWrapperGenerator.swift (~5292-5300) to emit the original call plus fsSetAttribute, regenerate FSSwiftUISelectors.swift (regenerate-swiftui-selectors.sh), update its tests. Not done.
Data: ~/work-scratch/ios/dumps-v4id (session 5066549580791808:1314125756544899191).

#### 2026-11-17T23:38:15Z

*delta:iOS Sightmaps · kind: move · from: shaving · to: shorn · thread: ksQQ7XXn8LWZS_SVA7rO2UYxbZLOAEE_fZIBxBCA0aLJyrhJPreUvVwLftHG*

moved: shaving -> shorn
