---
id: sightmap-3b7f
title: 'Implement SEP-0010: tree-closed component properties'
status: shorn
type: hairy
priority: 2
created: '2026-08-28T03:35:45Z'
tags:
- sightmap
- sep-0010
source: https://github.com/sightmap/sightmap/issues/282
---

Implementation herd for SEP-0010 (spec/seps/0010-tree-closed-component-properties.md): the offline, tree-closed rewrite of component property extraction. Origin: issue #282. DO NOT merge any child before SEP-0010 is Accepted; these are prep/sketch tasks. Surfaces: spec, library (offline extractor + matcher wiring + grammar validation), retire live JS extractor + transform, authoring skill. Design note: PATH.prop and exists:PATH resolve against the MATCHED tree (a descendant node whose ComponentMatch name equals the path segment), so the offline extractor runs after match, bottom-up (children before parents). text = accessible name (ComponentNode.Name); attr= reads Element.Attrs (impl-defined observed set). Related: FS producer cowpaths/mn#110124; upstream validation issue #284 / yak [sightmap-abc0](/sightmap/yaks/ab/sightmap-abc0.md).
