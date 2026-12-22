---
id: sightmap-f903
title: console/network ring buffers small + not reset per navigation (want --since/clear)
status: hairy
type: bug
priority: 2
created: '2026-07-31T21:46:33Z'
tags:
- devtools
- console
- network
source: https://github.com/sightmap/sightmap/issues/132
---

#### 2026-12-22T21:51:04Z

*yak-tidy-2212*

Triage against v0.43.0:

- done: `network list --since` (#609); `expect --console` / `--request` with `--since` (#609, #612)
- still open: the ring is a fixed 1000 entries (`collector.go`), and `console list` has neither `--since` nor `--json` (folded in from [sightmap-0e85](/sightmap/yaks/0e/sightmap-0e85.md), and item 6 of [sightmap-530e](/sightmap/yaks/53/sightmap-530e.md))
