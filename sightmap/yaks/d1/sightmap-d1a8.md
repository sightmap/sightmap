---
id: sightmap-d1a8
title: Vocabulary as typed per-kind schema
status: dead
type: task
priority: 2
created: '2026-08-21T22:07:39Z'
parent: sightmap-ba02
tags:
- design
- signals
---

Consumer declares the primitive signal vocabulary as a per-kind attribute schema (e.g. click:{selector,text}, network:{method,url,status:int,duration}). Opaque to the spec except its shape. This is what lets predicates be statically type-checked (network where status>=500 ok; click where status>=500 rejected) and gives counts/comparisons/time a typed home. Reframes a downstream consumer's hot-columns: schema, not privileged struct fields. OPEN: how the vocabulary is declared/associated with a corpus; how a corpus states which vocabulary it targets.

#### 2026-12-22T21:45:09Z

*yak-tidy-2212 · kind: move · from: hairy · to: dead · thread: ksQQra4Mqt-1RaqlOPxk4d5HZJLOAMg8P5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> dead
