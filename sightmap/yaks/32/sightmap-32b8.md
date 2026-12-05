---
id: sightmap-32b8
title: '#522: refuse a second daemon on one simulator; fail snapshot when the app is gone'
status: shorn
type: task
priority: 3
created: '2026-12-02T18:15:30Z'
parent: sightmap-e6e3
tags:
- review
- ios
prs:
- https://github.com/sightmap/sightmap/pull/522
---

#### 2026-12-02T18:15:36Z

*delta:iOS-Sightmaps · kind: move · from: hairy · to: shaving · thread: ksQQ7XXn8LWZS_SVA7rO2UYxbZLOAEE_fZIBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-12-02T18:34:08Z

*delta:iOS-Sightmaps*

Pushed 2c24137 to #522: start refuses a second daemon on one simulator (record in sessions/<UDID>/daemon.json, session_running naming the dir); snapshot/actions fail with app_not_running once the app pid is gone, status says exited, relaunch recovers. Tests: go vet, go test ./... on #522; merged into #532's head (conflicts resolved locally, not pushed) go test ./device ./cmd/sightmap, SIGHTMAP_DEVICE_E2E=iPhone 17 Pro TestE2E 224 s. Live on Burrito with the merged stack: walk-burrito.sh 5/5 screens with --probe; second start refused; kill -9 app -> app_not_running, relaunch ok; fill + secure fill (password in no log), Save Password sheet dismissed, scroll --until, network list (summary source).

#### 2026-12-02T18:34:09Z

*delta:iOS-Sightmaps · kind: move · from: shaving · to: shorn · thread: ksQQ7XXn8LWZS_SVA7rO2UYxbZLOAEE_fZIBxBCA0aLJyrhJPreUvVwLftHG*

moved: shaving -> shorn

#### 2026-12-02T18:38:39Z

*delta:iOS-Sightmaps*

Propagated up the stack with merge commits (no rewrite): #523 6935420, #532 02cbb32, #524 d6e9361, #526 1a436b9; all MERGEABLE, go vet + go test ./... clean at each. On #524 the session check became sessionOnDevice(), called from prepareIOS and prepareAndroid; app_not_running is iOS-only there (Android pids are the emulator's). Android not run live.
