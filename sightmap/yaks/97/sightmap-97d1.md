---
id: sightmap-97d1
title: 'browser navigate: a mode that doesn''t wait to settle'
status: hairy
type: task
priority: 3
created: '2026-12-08T02:15:52Z'
parent: sightmap-cd4b
tags:
- plumb-pilot
---

navigate always waits for load and settle, which hides transient states a check needs to see (a 'Loading…' line under ?latency=800). sightkick's driver works around it with eval location.assign plus a document-replaced marker. Want navigate --no-settle (return once the new document commits).
