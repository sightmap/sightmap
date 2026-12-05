---
id: sightmap-fbba.2
title: Rename to the Def convention (ComponentDef/RequestDef vs observed Component/Request)
status: shorn
type: task
priority: 2
created: '2026-08-03T20:39:20Z'
parent: sightmap-fbba
---

Rule/authoring side gets the Def suffix; observed runtime construct keeps the bare noun. match.SightmapComponent -> ComponentDef; requests -> RequestDef; result type = Match. Do it now while there are few consumers.

#### 2026-08-03T22:49:54Z

DONE (code, green). Renamed match.SightmapComponent -> match.ComponentDef and match.SightmapMatch -> match.ComponentMatch across the module (~40 files, 146+72 refs) via word-boundary rewrite. Preserved the domain sightmap-match-map helpers (buildSightmapMatchMap*, which build node->name maps, NOT the type). Did NOT create ViewMatch/RequestMatch (view/request matching returns defs directly -- YAGNI); observed log/exception types stay out of match (Family B). RequestDef/View unchanged. gofmt/build/vet/full go test ./... PASS. Uncommitted; Joel owns PR/changeset. The def-types-leaf-package reshape (unified cross-entity match engine without the sightmap<->match cycle) remains a separate future decision.