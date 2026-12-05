---
id: sightmap-e2a9
title: 'browser: assert requests in run scripts (method, path, body, count)'
status: hairy
type: task
priority: 3
created: '2026-12-03T23:56:56Z'
parent: sightmap-cd4b
tags:
- agent-pilot
---

Want `expect --request 'PATCH /api/issues/…' [--body-has k=v] [--count N] [--since-step]` and a `network` read with --method/--path filters. ~55 checks read the network log through eval (one write per edit, no request on an unchanged value, request order). Related: f903 (buffers not reset per navigation), 66f6.
