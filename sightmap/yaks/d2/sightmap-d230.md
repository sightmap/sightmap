---
id: sightmap-d230
title: 'lidar: replace mobile scaffolding rules with the shared projection (simplify comptree)'
status: shorn
type: task
priority: 2
created: '2026-11-20T20:19:27Z'
parent: sightmap-0fdb
depends_on:
- sightmap-0a2b
tags:
- ios
- lidar
- congruence
- jira
source: https://fullstory.atlassian.net/browse/FSNEXT-772
---

Goal: simplify lidar's mobile component tree by deleting its accumulated, unprincipled scaffolding rules and calling the shared projection ([sightmap-0a2b](/sightmap/yaks/0a/sightmap-0a2b.md)) instead, so lidar and `sightmap device` publish the same tree. Net code should go DOWN.

What goes (in `services/lidar/comptree/comptree.go` and `internal/comps/heuristics_mobile.go`): the mobile cases of `shouldFilter` (wrapperKind layout/passthrough, text-less text nodes), the single-child `wrapperKind` collapse in `convert`, wrapperLabel hand-down, the per-site id hand-off (`takeWrapperId`/`takeId`), and the hand-written class lists (`CHROME`-style: uikit.*, _uimaterial*, uidropshadow...). What stays: web paths, graphic collapse, control state, masking (`idNotTransferable` becomes the projection's app-id predicate).

Principle (see parent): a node survives iff it is focusable/tappable, has its own text or value, carries an app id, or is a named container (tablist, navigation). Everything else splices its children up. Superset is allowed: lidar may keep hidden decorations `device` cannot see.

Lidar imports the sightmap module as a pinned release (`go_repositories.bzl`, now v0.40.0), so this lands after a sightmap release containing [sightmap-0a2b](/sightmap/yaks/0a/sightmap-0a2b.md) and a version bump in mn. A first, independent step is possible in mn alone: apply the same rules inside comptree (no new dependency), prove on goldens, and switch to the library call once it ships.

Interacts with mn#116669 (merged), draft mn#117017 (borrowed ids as true selectors, `ids_mobile.go`) and mn#116606 (`in:` tap names); see the epic notes.
Verify: lidar goldens change deliberately and shrink; Burrito projected tree equals the shared package's expected tree.

#### 2026-11-23T22:17:58Z

*delta:iOS-Sightmaps*

Include the role vocabulary: lidar's roles for these nodes must match the projection's neutral kinds, and the large title UIKit draws (lidar: navigation, device: heading) needs one answer. See [sightmap-0a2b](/sightmap/yaks/0a/sightmap-0a2b.md).

#### 2026-11-25T21:01:16Z

*delta:iOS-Sightmaps*

Retired to Jira, 2026-11-25: FSNEXT-772 (https://fullstory.atlassian.net/browse/FSNEXT-772), under epic FSNEXT-767, which the team now owns.  Plan and findings: /doks/topics/ios-device-lidar-alignment.md. Further work is tracked in Jira, not here.

#### 2026-11-25T21:01:23Z

*delta:iOS-Sightmaps · kind: move · from: hairy · to: shorn · thread: ksQQ7XXn8LWZS_SVA7rO2UYxbZLOAEE_fZIBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shorn
