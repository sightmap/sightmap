---
id: sightmap-5a7e
title: 'browser: read web storage in run scripts and expect'
status: shaving
type: task
priority: 3
created: '2026-12-03T23:56:55Z'
parent: sightmap-cd4b
tags:
- agent-pilot
source: https://github.com/sightmap/sightmap/issues/602
prs:
- https://github.com/sightmap/sightmap/pull/611
---

Want `storage get KEY [--session]` and `expect --storage KEY=VALUE` / `--storage-absent KEY` (JSON-aware: `--storage KEY.path=V`). ~22 checks read localStorage/sessionStorage through eval today (drafts, persisted display options, favourites, last team).

#### 2026-12-07T21:32:59Z

*delta:sightmap*

Implemented on branch browser-verification-verbs (local only): browser storage get, expect --storage/--storage-absent/--session, JSON paths via sightmap.JSONPath, run step. See BRANCH-NOTES.md.

#### 2026-12-07T21:46:55Z

*delta:sightmap*

Final commit on branch browser-verification-verbs (local remote only, no PR): a74cef05. Changeset browser-storage.md.

#### 2026-12-07T22:06:08Z

*delta:App-Builder Bake-Off · kind: move · from: hairy · to: shaving · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAFwLw5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-12-11T00:06:04Z

*signals-design*

PR #611 opened (browser-verbs/storage), in GitHub stack #613 on origin/main 6be51408. Needs Joel's approving review; not merged.
