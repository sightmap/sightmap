---
id: sightmap-bc5c
title: 'compquery: a wildcard component'
status: hairy
type: task
priority: 3
created: '2026-12-07T22:09:36Z'
parent: sightmap-2acd
tags:
- plumb-pilot
---

Signal patterns in sightkick write request and component filters as component queries (status>=500, '*[path*=/api/x]' for any request). compquery knows only =, ^= and *=, and a component name is required, so sightkick rewrites comparisons to = before parsing and substitutes a sentinel for '*' (generator/internal/signals/parse.go rewriteCmp). Want <, <=, >, >=, != (numeric when both sides parse as numbers) and '*' as any component/request.

#### 2026-12-22T21:53:07Z

*yak-tidy-2212*

Narrowed: the comparison operators landed in #630 ([baeb577](commit:baeb5771)). Only the `*` wildcard component remains (`compquery/parse.go`). sightkick can now drop the comparison half of its query rewriting.
