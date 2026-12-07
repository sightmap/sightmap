---
id: sightmap-bc5c
title: 'compquery: comparison operators and a wildcard component'
status: hairy
type: task
priority: 3
created: '2026-12-07T22:09:36Z'
parent: sightmap-cd4b
tags:
- plumb-pilot
---

Signal patterns in sightkick write request and component filters as component queries (status>=500, '*[path*=/api/x]' for any request). compquery knows only =, ^= and *=, and a component name is required, so sightkick rewrites comparisons to = before parsing and substitutes a sentinel for '*' (generator/internal/signals/parse.go rewriteCmp). Want <, <=, >, >=, != (numeric when both sides parse as numbers) and '*' as any component/request.
