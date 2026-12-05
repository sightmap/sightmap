---
id: sightmap-92a2
title: Generalize framework-scoping-attribute filtering in probe attr capture
status: hairy
type: idea
priority: 4
created: '2026-09-02T02:56:13Z'
parent: sightmap-5a89
tags:
- authoring
---

Full-attribute capture (offline-attr-capture / f6fc) filters Angular's valueless _nghost-*/_ngcontent-* by skipping leading-underscore names. But other frameworks' scoping attrs still land in the model: Vue's data-v-<hash> is captured via the existing data-* rule (pre-existing, not a regression), and any future _-free hashed scoping attr would too. Consider a more general 'build-hashed scoping attribute' heuristic (valueless + hashed-suffix pattern) or a per-corpus ignore list, so multi-framework corpora stay clean. Low priority; leading-_ covers the dominant (Angular) case. Surfaced live on jetblue: 617 non-curated attrs pre-filter (mostly _ngcontent) -> 406 meaningful post-filter.
