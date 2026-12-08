---
id: sightmap-b33b
title: devtools collector stopped recording after repeated clear-storage/reload cycles
status: hairy
type: task
priority: 3
created: '2026-12-08T02:15:55Z'
parent: sightmap-cd4b
tags:
- plumb-pilot
---

Seen once by sightkick's signal driver: after several clear-storage + reload cycles in one session the network and console logs stopped growing while the app kept working; a fresh session fixed it. Not reproduced yet. The driver now probes liveness before each run.
