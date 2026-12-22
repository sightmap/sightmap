---
id: sightmap-af7a
title: Tags as boolean set-attributes
status: dead
type: task
priority: 3
created: '2026-08-21T22:07:40Z'
parent: sightmap-ba02
tags:
- design
- signals
---

A tag is a set-valued boolean attr; tags:[defect] == defect in tags. Static tags = unconditional set; SEP-0007 filter+tags = conditional set; derived-signal emit.tags = set on fire. So tags are the degenerate corner of a general attribute setter. Model internally as one distinguished set-valued attr; KEEP tags: as authoring sugar. OPEN: whether/when to expose a general set:{severity:high} authoring form (mostly earns its keep on derived signals where the value is computed).

#### 2026-12-22T21:45:09Z

*yak-tidy-2212 · kind: move · from: hairy · to: dead · thread: ksQQra4Mqt-1RaqlOPxk4d5HZJLOAMg8P5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> dead
