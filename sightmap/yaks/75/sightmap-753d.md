---
id: sightmap-753d
title: Corpus.ViewForURL uses first-match, not most-specific-wins (library/spec divergence)
status: shorn
type: bug
priority: 2
created: '2026-07-26T02:35:18Z'
tags:
- corpus
- library
- spec
- loudness
source: https://github.com/sightmap/sightmap/issues/36
---

Validated in go/sightmap/corpus.go ViewForURL (L123): it returns the FIRST view whose route matches in slice order, but the spec documents view resolution as most-specific-wins with definition-order as the tiebreak only. The CLI's own observation path resolves correctly (per Chip's eval C8), so there are effectively two view-resolution semantics — and the EXPORTED library function that downstream consumers (Subtext) import is the wrong one. Fix: make ViewForURL pick the most-specific matching route (longest/most-constrained pattern), falling back to definition order on ties, matching the spec and the CLI. The docs already admit this gap. Found by Chip's eval (C8).
