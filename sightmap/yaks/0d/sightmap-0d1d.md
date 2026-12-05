---
id: sightmap-0d1d
title: '''report requires per-view url: (loader reads file-level only) + url: not in'
status: shorn
type: bug
priority: 2
created: '2026-07-27T03:29:56Z'
tags:
- report
- cli
- loader
- schema
source: https://github.com/sightmap/sightmap/issues/64
---

Plane 0.15.5 eval C15. 'sightmap report' dead-ends: declaring url: on each view still prints 'no views with URLs found'. Root cause: loader.go reads url: only at the FILE level (URL: vf.URL from rawFile), not per-view, so per-view url: is dropped and report sees v.URL empty for all. Separately, url: is not in the published JSON Schema (additionalProperties:false), so a corpus authored to satisfy report fails schema validation. Fix: decide where url: lives (per-view, loaded + schema-permitted) or have report derive a representative URL from the captured view set; then make report work. Ties to f9b9 (url: schema decision). Validate: run report on a corpus with per-view url:.
