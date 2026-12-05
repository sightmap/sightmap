---
id: sightmap-f422
title: 'snapshot tree hygiene: exclude non-content nodes from tree-out'
status: shorn
type: task
priority: 1
created: '2026-09-20T14:56:57Z'
---

tree-out / --json should be app content only — safe as an authoring/golden fixture with no post-processing.

Two filters:
1. Drop the CLI's own injected overlay (#__sightmap-overlay, #__sightmap-tooltip). Currently isVisible + !isIgnored, so they leak into the tree JSON and enumerate as bogus candidates.
2. Drop non-rendered nodes: <head>/<script>/<meta>/<link>/<style> and similar.

#### 2026-09-21T19:33:06Z

*Joel Webber*

Implemented in go/extract/build.go: walkDOMNode now prunes non-content nodes + subtrees before recursing, via isNonContentNode() — injected overlay ids (#__sightmap-overlay/#__sightmap-tooltip) and non-rendered tags (head/script/style/meta/link/title/noscript/template/base). Returns (nil,nil) so descendants aren't promoted. Test TestPruneNonContentNodes (proves pruning even when the nodes were probed+tagged). gofmt clean; go build + full go test ./... green; changeset .changeset/snapshot-tree-hygiene.md (patch). Left UNCOMMITTED on branch claude/browser-explore-grow (separate concern — recommend cherry-pick to a branch off main). Leaving yak shaving pending review/land.