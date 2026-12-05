---
id: sightmap-5a7e
title: 'browser: read web storage in run scripts and expect'
status: hairy
type: task
priority: 3
created: '2026-12-03T23:56:55Z'
parent: sightmap-cd4b
tags:
- plumb-pilot
---

Want `storage get KEY [--session]` and `expect --storage KEY=VALUE` / `--storage-absent KEY` (JSON-aware: `--storage KEY.path=V`). ~22 checks read localStorage/sessionStorage through eval today (drafts, persisted display options, favourites, last team).
