---
id: sightmap-e6e3
title: 'Review sightmap/sightmap#522: device: drive a native iOS app in the local iOS Simulator'
status: shorn
type: chore
priority: 2
created: '2026-12-01T12:16:06Z'
parent: sightmap-0b71
tags:
- review
- github
source: https://github.com/sightmap/sightmap/pull/522
due: 2026-12-03
request_cleared: true
---

Review requested of you by @chandlervdw: https://github.com/sightmap/sightmap/pull/522

#### 2026-12-02T15:20:16Z

*delta*

Re-requested after `sightmap-1add` was sheared (that yak held the earlier look at these three; its checklist is in [iOS view trees, sightmap and Fullstory](https://github.com/cowpaths/joel/blob/yaks/doks/topics/ios-view-trees.md)). Triage from PR metadata only, no diff read:

- #522 is the base of the iOS half: +10266/-53, so the biggest thing in the queue. Chandler and `indent` have each commented several times, and `jurassix` is also requested.
- #523 (+2928/-28) and #532 (+2677/-23) sit on it. #532 is all green; #523 has one check still pending.
- Order: #522, then #523, then #532. Landing order of the whole stack is still an open item in [iOS: aligning sightmap device and lidar component trees](https://github.com/cowpaths/joel/blob/yaks/doks/topics/ios-device-lidar-alignment.md).

#### 2026-12-02T17:13:01Z

*delta:iOS-Sightmaps · kind: move · from: hairy · to: shaving · thread: ksQQ7XXn8LWZS_SVA7rO2UYxbZLOAEE_fZIBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-12-02T17:20:19Z

*delta:iOS-Sightmaps*

Review pass, 2 Dec 2026, head 483b519 (built, go vet + go test ./... clean; driven live on Burrito, iPhone 17 Pro sim, iOS 26.2).
- Since 9843c66 the PR's own code is unchanged: one new commit (SEP-0024 text, route-only views hold against page names, ties to #528/SEP-0027) plus my 11-20 main merge.
- Old checklist: tabs read by hit test OK; (selected) shown OK; long $TMPDIR (81 chars) OK.
- Still open: a second `start` from another --sightmap-dir on the same simulator starts a second daemon, relaunches the app, and shares sessions/<UDID>/ (daemon.log, app-stdout/stderr truncated); the first daemon's status keeps reporting the dead app pid.
- New: after the app dies (seen via #532's probe crash), `snapshot` describes SpringBoard (home-screen icons) as the app's screen, 13 orphaned, instead of failing "app not running".
- Alignment: docs recommend [identifier="…"] as the readable form; lidar has no `identifier` attr (only Element.Id), so [id="…"] or escaped #id is the portable form. Role tags (navbar/tabbar/other/textfield/image) differ from lidar's and #561's planned vocabulary; mark them provisional.
- #532 (6d6b9f4): probe still uses makeViewDebugData; the nav-query @Query repro still kills the app through `device start --probe`. New commits are SEP-0026/docs only (type attr on the element, module prefix stripped, projection folds wrapper): matches the plan.

#### 2026-12-03T05:41:38Z

*Joel Webber · kind: move · from: shaving · to: shorn*

moved: shaving -> shorn

#### 2026-12-03T05:41:38Z

*Joel Webber · kind: change*

Merged
