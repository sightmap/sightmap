---
id: sightmap-5879
title: Route matching ignores trailing slashes — view matching silently dead on most
status: shorn
type: bug
priority: 1
created: '2026-07-26T15:36:20Z'
tags:
- corpus
- routing
- loudness
source: https://github.com/sightmap/sightmap/issues/33
---

Validated: go/sightmap/corpus.go routeToRegex (L150) builds ^pattern$ with NO trailing-slash normalization, and MatchRoute/ViewForURL pass the raw URL path. The schema/docs promise 'trailing slashes are normalized away', but 'route: /*/projects' can't match '/acme-corp/projects/'. Plane (and most Django/Rails/React-Router apps) append '/' to every URL, so ZERO views match -> no [View:] header, no view memory, no view-scoped components, with NO error anywhere. Both the Plane and Top Five evals rank this the #1 fix. Chip's Plane corpus works around it by writing every route WITH a trailing slash (/*/projects/). Fix: normalize a trailing '/' off BOTH the pattern and the path (except root '/') before matching — backward-compatible with the workaround routes. Add an integration fixture whose URLs carry trailing slashes. RELATED: ':param' segments also aren't normalized to '*' in view routes (schema claims they are) — fold that normalization in here. Origin: Plane eval D3 (+D10 :param).
