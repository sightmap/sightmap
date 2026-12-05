---
id: sightmap-223a
title: 'Investigate: record accessibility data in the native capture'
status: dead
type: task
priority: 3
created: '2026-11-20T20:19:29Z'
parent: sightmap-0fdb
tags:
- ios
- sdk
- investigation
---

Investigation, needs diplomacy with the native-mobile team before any design. The capture has no accessibility traits and only `label` plus UIKit ids; SwiftUI ids and roles reach lidar only through the FS SwiftUI plugin. The Simulator probe reads the in-process accessibility tree (ids, labels, traits, frames) and joins elements to layers by frame ([sightmap-47c1](/sightmap/yaks/47/sightmap-47c1.md): 47 of 48 interactive elements joined).
Questions: could the SDK/plugin record AX data (identifier, label, traits, isAccessibilityElement) per layer or per element in the capture; what does it cost (CPU, bytes, privacy/masking implications); where do lidar's roles for SwiftUI come from today; what does Android offer. Joel will discuss with the mobile capture team first. Output: a proposal, not code.
Related: the FS SwiftUI plugin already carries ids/type (mn#110080 fixed ids); the open compile bug with `.accessibilityIdentifier` then `.accessibilityCustomContent` is Martin's.

#### 2026-11-24T22:23:13Z

*delta:iOS-Sightmaps*

Dropped (Joel, 24 Nov 2026: no a11y role/state in SDK or plugin for now). SwiftUI builds accessibility nodes only while assistive tech is active; Maciej's phone spike: ScrollView buttons, TextField/Picker/Stepper get nothing with VoiceOver off; the only full fix is a private process-wide override (+16-18 MB). See /doks/topics/ios-device-lidar-alignment.md, 'What we tried and dropped'.

#### 2026-11-24T22:23:14Z

*delta:iOS-Sightmaps · kind: move · from: hairy · to: dead · thread: ksQQ7XXn8LWZS_SVA7rO2UYxbZLOAEE_fZIBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> dead
