---
id: sightmap-7423
title: sightmap browser eval doesn't await promises (blocks testing async page/tool code)
status: shorn
type: idea
priority: 3
created: '2026-09-02T01:27:37Z'
parent: sightmap-5a89
tags:
- ergonomics
---

eval returns JSON-serializable values only and does NOT await a returned Promise (an async IIFE returns {}). Testing the injected sightkick runtime required a stash-and-poll workaround (window.__r = ...; then a 2nd eval reads it). An --await flag (or eval awaiting a top-level Promise via CDP awaitPromise) would make driving async page code / WebMCP executeTool() first-class. Hit repeatedly dogfooding sightkick tools on jetblue.

#### 2026-09-02T02:54:11Z

DONE. EvalJSON now runs Runtime.evaluate with awaitPromise:true (no-op for sync results), and runEval bounds the CLI eval with a 30s timeout (conn.call honors ctx). Async IIFE / awaited executeTool() now return the resolved value instead of {}; stash-and-poll no longer needed. Live-verified. Shipped GH #131 -> PR #302 (branch eval-await-promise, stacked on #301), changeset patch.