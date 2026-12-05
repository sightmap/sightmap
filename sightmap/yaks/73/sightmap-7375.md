---
id: sightmap-7375
title: snapshot exits 0 when the corpus fails to parse (silent for automation)
status: shorn
type: bug
priority: 2
created: '2026-07-26T02:16:33Z'
tags:
- snapshot
- cli
- loudness
source: https://github.com/sightmap/sightmap/issues/39
---

Validated in go/cmd/sightmap/cmd_snapshot.go (L76): loadCorpus's error is printed to stderr but not returned, so malformed corpus YAML -> snapshot prints 'load corpus: ...' and still exits 0 (rendering an un-annotated tree). loadCorpus already distinguishes absent (nil,nil) from parse-error (nil,err); a genuine parse error should be fatal (exit 1) while a missing corpus stays non-fatal. validate correctly exits 1. Found by Chip's eval (Phase 5).
