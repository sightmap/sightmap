---
id: sightmap-c96e
title: 'lidar: read SwiftUI draw-op text from the capture'
status: shorn
type: task
priority: 2
created: '2026-11-20T20:19:28Z'
parent: sightmap-0fdb
tags:
- ios
- lidar
- text
- jira
source: https://fullstory.atlassian.net/browse/FSNEXT-767
---

Text hook, lidar side. SwiftUI text is draw ops in the capture, not a view text field, so lidar shows rows without text unless the FS SwiftUI plugin recorded it. Maciej: the strings are in the capture as draw ops even without the plugin ("most apps").
Find how the player/renderer decodes them; decide whether lidar can reuse that decoder. Candidate home: where `viewText` is read in viewtree/comps. Layers that draw Text are `CGDrawingLayer`s (33 of 33 on the Burrito menu), so location is known without the strings.
Supersedes the SDK scanner text patch (branch joel/ios-sightmaps-experiments) if it works; that patch covers only plugin users. Own PR, separate from the projection.
Expected result: text on SwiftUI nodes in lidar for non-plugin apps; then corpora that must key on text can do so on both ends.

#### 2026-11-25T21:01:18Z

*delta:iOS-Sightmaps*

Retired to Jira, 2026-11-25: FSNEXT-767 (https://fullstory.atlassian.net/browse/FSNEXT-767), under epic FSNEXT-767, which the team now owns. Text has no ticket of its own: the epic's goals leave text open (lidar draw-op text vs. allowing text to differ on instrumented builds). Plan and findings: /doks/topics/ios-device-lidar-alignment.md. Further work is tracked in Jira, not here.

#### 2026-11-25T21:01:24Z

*delta:iOS-Sightmaps · kind: move · from: hairy · to: shorn · thread: ksQQ7XXn8LWZS_SVA7rO2UYxbZLOAEE_fZIBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shorn
