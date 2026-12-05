---
id: sightmap-768a
title: 'Implement the dependencies: field (SEP-0001)'
status: hairy
type: feature
priority: 3
created: '2026-07-26T16:54:52Z'
tags:
- loader
- spec
source: https://github.com/sightmap/sightmap/issues/53
---

The 'dependencies:' field documented on views and components (SEP-0001, spec/seps/0001-dependencies-field.md) is not read by the loader — the rawComponent/rawFile structs have no such field, so authored 'dependencies:' values are silently dropped. Per the spec it is CURATION-TIME metadata only: it declares supplementary source files (minimatch globs, project-root-anchored, '!' negates) whose changes SHOULD trigger re-curation of the entry, and runtime consumers MUST NOT incur page-load cost from it. Implement: parse the field, and expose it to curation tooling (e.g. map a changed file -> the views/components that depend on it). Ties to the SEP-status reconciliation ([sightmap-4c1d](/sightmap/yaks/4c/sightmap-4c1d.md)): SEP-0001 stays Draft until this lands.
