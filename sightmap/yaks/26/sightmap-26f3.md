---
id: sightmap-26f3
title: 'Review sightmap/sightmap#526: device: Android emulator fixes: keyboard region, icon glyphs, home screen, AVD boot, coverage and covered checks'
status: hairy
type: chore
priority: 2
created: '2026-11-04T18:51:30Z'
parent: sightmap-0b71
tags:
- review
- github
source: https://github.com/sightmap/sightmap/pull/526
due: 2026-11-06
---

Review requested of you by @chandlervdw: https://github.com/sightmap/sightmap/pull/526

#### 2026-11-05T19:53:24Z

*delta*

**Triage 2026-11-05** (from PR metadata and existing review threads; diffs not read).

Chandler, +1837/-57 over 32 files, stacked on #524 (so review that first). Mostly tests and fixtures (22 of 32 files); 7 code files in `go/device`. CI green. The bot's four findings (full-display frame fallback, covered hint under the keyboard) all show fix commits.