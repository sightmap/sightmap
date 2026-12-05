---
id: sightmap-c642.2
title: Sweep stray local yak-ref tokens from code, docs, and skills
status: shorn
type: task
priority: 1
created: '2026-07-24T21:12:33Z'
parent: sightmap-c642
---

Remove tokens like go-snap.5, go-snap.2/.6/.7/.10, go-0047, go-0048, go-0053, go-stck, go-tabg, go-3404 wherever they leaked into comments, docs (docs/**), and skills (skills/**, go/skills mirror). They are local-only yak IDs; delete WITHOUT replacement commentary. Grep: 'go-[a-z0-9]+\.[0-9]' and 'go-[0-9]{4}'.

#### 2026-07-24T23:31:53Z

Swept all internal task-ID tokens (42 distinct) from 35 files: regex pass removed pure citation-parentheticals (incl backtick-wrapped), then curated literal replacements fixed ~40 inline/prose residues. Regenerated go/skills mirror via 'go generate ./skills/...'. Zero tokens remain anywhere; gofmt/build/test green. Landed together with the machete on branch chore/cli-teardown-machete-sweep -> PR #12.