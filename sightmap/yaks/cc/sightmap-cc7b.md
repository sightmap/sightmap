---
id: sightmap-cc7b
title: browser install is a no-op on Linux — FindChrome never checks ~/.sightmap/browsers/
status: shorn
type: bug
priority: 1
created: '2026-07-26T02:16:22Z'
tags:
- browser
- install
- linux
source: https://github.com/sightmap/sightmap/issues/44
---

Validated in go/browser/launcher.go FindChrome (L146-153): the Linux branch only does exec.LookPath for google-chrome/chromium binaries; unlike the macOS branch it never checks the sightmap-managed Chrome-for-Testing install (InstalledCfTPath, ~/.sightmap/browsers/). So on Linux 'browser install' downloads 184MB that the CLI then can't find, and 'browser start' fails with 'no Chrome binary found in PATH on Linux'. No doc mentions a PATH requirement. Fix: have the Linux (and Windows) FindChrome branch check the managed CfT install first, mirroring macOS. Found by Chip's eval (P2-1).

#### 2026-07-27T03:31:14Z

Plane 0.15.5 eval C3/D1 re-confirms on a bare box: after a successful 'browser install' (Chrome-for-Testing 151 → ~/.sightmap/browsers/), 'browser start' still fails 'no Chrome binary found in PATH'. Also flags: no --chrome-path flag to point start at a binary. Blocker for a doc-following user on a headless box.

#### 2026-07-31T18:10:58Z

First-run blocker on Linux (standard agent/CI env): browser install→start hard-broken. Bumped to p1 per new-user-impact review.