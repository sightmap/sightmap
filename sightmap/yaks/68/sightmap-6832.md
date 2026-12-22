---
id: sightmap-6832
title: 'browser: mobile viewport emulation (touch, hover:none, dpr) and a start viewport'
status: hairy
type: feature
priority: 3
created: '2026-12-09T05:20:15Z'
parent: sightmap-cd4b
tags:
- browser
- agent-pilot
---

Found while giving a test app (todo-next, potemkin) viewport environments: desktop and mobile checks that read computed style.

What works: `browser tabs resize W H` sets the viewport, and it survives navigation and `clear-storage`, so a checker can resize before each load. What doesn't:

- **Emulation is width and height only.** `tabs resize` calls Emulation.setDeviceMetricsOverride with deviceScaleFactor 1 and mobile:false: no touch, `(hover: none)` and `(pointer: coarse)` stay false, no device scale factor, no mobile user agent. A layout that keys on those media queries can't be reached, and a signal that can't work on a touch device (hover) can't be tried there. Want `tabs resize W H --mobile` (or `--device NAME`), with `--dpr N`.
- **No viewport on start.** A fresh `browser start --headless` page is 756x413, so every check has to resize first or it judges an arbitrary size. Want `start --viewport WxH`, and `get page` reporting the viewport.
- **No resize in `run` scripts** (the second half of sightmap-07ee), so a run script can't walk a page across breakpoints.

#### 2026-12-22T21:53:10Z

*yak-tidy-2212*

Narrowed in triage: keep mobile/touch/dpr emulation (`tabs.go` hard-codes `mobile:false`, dpr 1). The start-viewport bullet belongs to [sightmap-ded6](/sightmap/yaks/de/sightmap-ded6.md); the resize-in-run bullet goes with `run` ([sightmap-afb5](/sightmap/yaks/af/sightmap-afb5.md)).
