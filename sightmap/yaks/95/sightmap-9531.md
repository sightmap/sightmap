---
id: sightmap-9531
title: Capture sets keyed by defining-file (SourceFile), not view — single-file corpora
status: hairy
type: bug
priority: 2
created: '2026-07-26T02:16:22Z'
tags:
- capture
- viewset
source: https://github.com/sightmap/sightmap/issues/37
---

Validated in go/sightmap/corpus.go SnapBasename (L74): it prefers View.SourceFile (the YAML filename without extension) over the view name. So when many views are declared in one file (e.g. the shipped views.yaml layout), they ALL share snapshots/<file>/ as their capture set. The novelty gate and coverage/report then treat unrelated views as one set — a /login capture is rejected as 'nothing new' vs a home-feed capture, and coverage/report conflate them. Contradicts the spec's 'file layout has no semantic meaning'. Fix: key capture sets by the view (sanitized Name), not the source file. burrito's one-file-per-view corpus is unaffected since Name==SourceFile there. Found by Chip's eval (Phase 5).
