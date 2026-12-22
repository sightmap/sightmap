---
id: sightmap-839d
title: Attribute namespace and provenance
status: dead
type: task
priority: 2
created: '2026-08-21T22:07:39Z'
parent: sightmap-ba02
tags:
- design
- signals
---

One flat typed attr map per signal, written by three provenances: built-in (platform, from raw event), property (extracted from matched sightmap entity via properties:), authored (set by tag/rule). They collide even in the single-match case (click built-in text vs a ProductCard property named text). Decision: property attrs addressed qualified as Name.property; built-ins stay bare; unqualified property access only as sugar when unambiguous.

#### 2026-12-22T21:45:09Z

*yak-tidy-2212 · kind: move · from: hairy · to: dead · thread: ksQQra4Mqt-1RaqlOPxk4d5HZJLOAMg8P5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> dead
