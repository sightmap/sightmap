---
id: sightmap-a6c1
title: Circular $ref in a corpus hangs every corpus-loading command (DoS)
status: shorn
type: bug
priority: 1
created: '2026-07-26T02:16:09Z'
tags:
- loader
- corpus
- loudness
source: https://github.com/sightmap/sightmap/issues/34
---

Validated in go/sightmap/loader.go flattenOne (L244). $ref is expanded by replacing the node with the named global and then recursing into its children, with NO cycle detection (parentChain is tracked but never consulted). A global component whose child is a $ref back to itself (or any ref cycle) recurses unboundedly -> the goroutine stack grows until it panics / appears to hang. This affects EVERY command that loads a corpus (validate, snapshot, coverage, lint, ...), so a single malformed corpus is a denial-of-service. Spec requires a 'ref-circular' error instead. Fix: detect cycles during expansion (e.g. track the set of ref names on the current chain and error/skip on repeat) and surface 'ref-circular'. Found by Chip's eval (Phase 5).
