---
id: sightmap-e8ca
title: browser click on a disabled element should fail
status: hairy
type: task
priority: 3
created: '2026-12-08T02:15:53Z'
parent: sightmap-cd4b
tags:
- plumb-pilot
---

Clicking a disabled button exits 0 and does nothing, so a driver can't tell an action didn't happen. Fail (non-zero, 'target is disabled') unless --force.
