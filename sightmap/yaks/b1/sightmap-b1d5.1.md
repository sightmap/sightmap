---
id: sightmap-b1d5.1
title: PR 216 — fix duplicate wg.Add in attachTab (Stop deadlock)
status: shorn
type: bug
priority: 1
created: '2026-08-17T16:00:00Z'
tags:
- browser
---

TestCollectorStop_LiveTabNoDeadlock hangs at collector.go:117 (c.wg.Wait).

Root cause: bad merge of 232 into 216. attachTab now has TWO c.wg.Add(1) (one
inside tabsMu lock per 232's design, one stray before `go c.drain`), but drain
does a single `defer c.wg.Done()`. Counter never reaches 0.

Verified against 232's original commit 29d95cc: canonical attachTab has a SINGLE
Add inside the lock. Fix = delete the stray `c.wg.Add(1)` before `go c.drain`.
(The merge also correctly picked up finishedCh from main — leave that.)
