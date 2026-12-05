---
id: sightmap-0b71
title: 'Review stack: sightmap device Android, and the subtext device/doctor skills'
status: shaving
type: task
priority: 2
created: '2026-11-05T19:01:13Z'
tags:
- review
---

Chandler's `sightmap device` work, and the Subtext skills that describe it. Three chains in two repos, reviewed together because the skills say what the CLI does. The table below (rebuilt by review-watch each scan) lists every PR in each chain with CI and approvals.

## Chains

- sightmap: `#522` → `#523` → `#524` → `#526`, and `#532` on `#523`. `#522`, `#523` and `#532` are the iOS half and belong to [sightmap-1add](/sightmap/yaks/1a/sightmap-1add.md) (shaving); `#524` and `#526` are Android and are the yaks here.
- subtext: `#40` → `#42` (device skill and its Android coverage).
- subtext: `#38` → `#41` (doctor skill and its verified Android reference).

## Notes

Anything that cuts across iOS and Android, or across the CLI and the skills, goes on this yak. Per-PR notes stay on the child.

<!-- review-watch:stack-status -->
## Stack status

### sightmap: device: drive Android apps through adb

| PR | Author | Size | CI | Approved by | Yours | Yak | On |
|---|---|---|---|---|---|---|---|
| [#524](https://github.com/sightmap/sightmap/pull/524) device: drive Android apps through adb | chandlervdw | +3518/-137, 38f | passing | - | requested | sightmap-b93a | main |
| [#526](https://github.com/sightmap/sightmap/pull/526) device: Android emulator fixes: keyboard region, icon glyphs | chandlervdw | +1837/-57, 32f | passing | - | requested | sightmap-26f3 | #524 |

### subtext: Add subtext-device skill: Subtext layer for `sightmap device`

| PR | Author | Size | CI | Approved by | Yours | Yak | On |
|---|---|---|---|---|---|---|---|
| [#40](https://github.com/fullstorydev/subtext/pull/40) Add subtext-device skill: Subtext layer for `sightmap device | chandlervdw | +374/-2, 8f | none | - | requested | fullstory-3976 | main (mentions #522) |
| [#42](https://github.com/fullstorydev/subtext/pull/42) subtext-device: Android coverage | chandlervdw | +85/-0, 3f | none | - | requested | fullstory-46a3 | #40 |

### subtext: Add subtext-doctor skill for checking Subtext setup on any platform

| PR | Author | Size | CI | Approved by | Yours | Yak | On |
|---|---|---|---|---|---|---|---|
| [#38](https://github.com/fullstorydev/subtext/pull/38) Add subtext-doctor skill for checking Subtext setup on any p | chandlervdw | +495/-2, 9f | none | - | requested | fullstory-da5c | main |
| [#41](https://github.com/fullstorydev/subtext/pull/41) subtext-doctor: verified Android reference | chandlervdw | +83/-11, 4f | none | - | requested | fullstory-f044 | #38 |
<!-- /review-watch:stack-status -->

#### 2026-12-02T17:13:01Z

*delta:iOS-Sightmaps · kind: move · from: hairy · to: shaving · child: sightmap-e6e3 · thread: ksQQ7XXn8LWZS_SVA7rO2UYxbZLOAEE_fZIBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-12-02T17:13:01Z

*delta:iOS-Sightmaps · kind: move · from: hairy · to: shaving · child: sightmap-e6e3 · thread: ksQQ7XXn8LWZS_SVA7rO2UYxbZLOAEE_fZIBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving
