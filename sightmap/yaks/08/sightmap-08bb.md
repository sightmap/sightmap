---
id: sightmap-08bb
title: 'Burrito iOS comparison kit in potemkin: corpus, device walk, captures'
status: shorn
type: task
priority: 2
created: '2026-11-24T00:20:27Z'
parent: sightmap-0fdb
tags:
- ios
- potemkin
---

Commit the smallest set that reproduces doks/topics/ios-device-lidar-alignment.md for Chandler and Maciej: the id-only corpus beside the app, one device walk script (tested live), the five-screen captures each column of the dok quotes, and the existing native/scripts/ios-fs for the Fullstory side. Drop the Python reference (superseded by go/projection) and the scratch matrix.

#### 2026-11-24T00:20:33Z

*delta:iOS-Sightmaps · kind: move · from: hairy · to: shaving · thread: ksQQ7XXn8LWZS_SVA7rO2UYxbZLOAEE_fZIBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-11-24T00:25:38Z

*delta:iOS-Sightmaps*

Done: https://github.com/fullstorydev/potemkin/pull/20 (branch joel/ios-sightmap-kit, one commit, 25 files). Corpus at native/ios-swiftui/.sightmap; walk-burrito.sh run live (5 clicks, 5 snapshots, menu 10/10 T1, trees identical to the earlier proj-run); captures for device, lidar-stock, lidar-plugin; the uncommitted native/scripts/ios-fs folded in (README pointer; fs-launch picks the booted simulator). Found: ios-fs/probe-layers.m is #532's probe plus a layer walk that decodes plugin tags through FSSwiftStuff (SDK-internal), README now says so. Dropped from the kit: the Python reference (go/projection replaces it), scratch matrix states A-C and E, the pdump-only captures. Device snapshots are committed as .txt because the repo ignores *.snap. Also pushed mn joel/ios-sightmaps-experiments.

#### 2026-11-24T00:25:39Z

*delta:iOS-Sightmaps · kind: move · from: shaving · to: shorn · thread: ksQQ7XXn8LWZS_SVA7rO2UYxbZLOAEE_fZIBxBCA0aLJyrhJPreUvVwLftHG*

moved: shaving -> shorn
