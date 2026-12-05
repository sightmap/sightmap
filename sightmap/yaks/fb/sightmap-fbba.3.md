---
id: sightmap-fbba.3
title: '''Flat wire IR: expand $ref, flatten to compound selectors[] + parentChain[]'
status: shorn
type: task
priority: 2
created: '2026-08-03T20:39:20Z'
parent: sightmap-fbba
---

Loader compiles the hierarchical raw* authoring types into a flat IR: refs expanded away; each ComponentDef carries compound selectors[] (only matcher input) + parentChain[] ancestor NAMES (classification/display only, omitempty, never matched). Emit in stable pre-order so consumers reconstruct the authored tree from names + array order without a pointer graph or post-deserialize fixup.

#### 2026-08-03T23:15:39Z

DONE (code, green). The flatten was already deterministic pre-order (filepath.WalkDir lexical file order + DFS declaration order) -- locked it with TestLoadDir_DeterministicPreOrder + a doc note on flattenAll. Committed on the joel/sightmap-corpus-wire branch as part of the wire PR bookend. gofmt/build/full go test ./... PASS.