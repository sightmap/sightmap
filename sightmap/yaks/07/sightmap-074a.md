---
id: sightmap-074a
title: 'source: field parsed and dropped; [src:] never renders'
status: hairy
type: bug
priority: 2
created: '2026-07-26T02:16:44Z'
tags:
- loader
- docs
- spec
source: https://github.com/sightmap/sightmap/issues/46
---

Validated: the schema/docs (reference/schema.md, index.mdx 'What an agent sees' shows '[src: src/components/DatePicker.tsx]'; README 'definitions link back to their source files') promise a component/view/request 'source' field rendered inline as '[src: …]' in enriched snapshots, plus a 'dependencies' field. But go/sightmap/loader.go rawComponent has no Source/Dependencies fields — they're never parsed, and nothing in observe/render emits '[src:]'. So a headline capability is entirely absent from the reference CLI. Fix: either implement parsing of source/dependencies and '[src:]' rendering in enriched snapshots, or walk back the claims in docs+README. Found by Chip's eval (C9).

#### 2026-07-26T15:38:01Z

Plane eval (D4) independently reconfirms: source: authored on views + components throughout Chip's Plane corpus, all dropped by the loader; the landing-page '[src: path]' demo output cannot be produced by v0.15.0. 'dependencies:' likewise absent from the loader structs.

#### 2026-07-26T16:54:52Z

Split: 'dependencies:' carved out into its own yak (it's curation-time metadata, a distinct concern from [src:] source-link rendering). This yak is now source:-only.