---
id: sightmap-b93a
title: 'Review sightmap/sightmap#524: device: drive Android apps through adb'
status: hairy
type: chore
priority: 2
created: '2026-11-04T18:51:31Z'
parent: sightmap-0b71
tags:
- review
- github
source: https://github.com/sightmap/sightmap/pull/524
due: 2026-11-06
---

Review requested of you by @chandlervdw: https://github.com/sightmap/sightmap/pull/524

#### 2026-11-05T19:53:23Z

*delta*

**Triage 2026-11-05** (from PR metadata and existing review threads; diffs not read).

Chandler, +3479/-120 over 37 files; 14 code files in `go/device`, the rest docs and tests. Opened Oct 29, no human review. Sits on #523, which fails CI (schema sync, build + test, embedded js), so this PR's checks show green but its base does not.

- The bot raised 5 inline findings; the one rated a bug is the Android console losing startup logs and going silent after a failed launch. Four are marked fixed, so check that one first.
- Chandler left five self-comments on the PR; read them before the diff.