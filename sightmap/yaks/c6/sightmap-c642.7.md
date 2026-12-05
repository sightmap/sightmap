---
id: sightmap-c642.7
title: Extract the `observe` package (live acquisition + annotated render + property
status: shorn
type: task
priority: 2
created: '2026-07-24T21:12:34Z'
parent: sightmap-c642
depends_on:
- sightmap-c642.4
- sightmap-c642.5
---

New `observe` package = the Tier-B live-acquisition operation. Entrypoint observe.Page(ctx, conn, corpus, opts) -> *observe.Result (tree + matches + extracted props + coverage), plus the annotated-tree rendering orchestration (writeOutput/writeGuide/writeCoverage/writeTrace/writeT2Trace) and the DOM property extraction (extractProperties + its JS). Imports browser + sightmap(corpus) + match + coverage + render; sightmap/corpus stays browser-free. snapshot and capture both call observe.Page; gap consumes observe + coverage. This is the shared 'connect->extract->match->annotate' flow that ~10 commands copy-paste today.
