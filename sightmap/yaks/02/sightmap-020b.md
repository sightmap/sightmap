---
id: sightmap-020b
title: 'browser keys: a key sequence types faster than a picker opens (''p 1'' loses the 1)'
status: hairy
type: bug
priority: 3
created: '2026-11-24T02:15:00Z'
parent: sightmap-cd4b
tags:
- browser
- plumb-pilot
---

#### 2026-11-24T02:15:23Z

*tracker-design*

keys 'p 1' sends both keys before the picker that p opens has mounted, so the 1 goes nowhere; checks split it into two keys calls with --settle between. Want: keys --settle between strokes (or a per-key wait for focus change), or document the split.
