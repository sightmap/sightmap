---
id: sightmap-3987
title: Port DevTools extension property extraction to tree-closed model (SEP-0010)
status: shorn
type: hairy
priority: 3
created: '2026-08-28T17:28:47Z'
parent: sightmap-3b7f
depends_on:
- sightmap-3d10
tags:
- sightmap
- sep-0010
- extension
source: https://github.com/sightmap/sightmap/pull/287
---

The embedded Chrome DevTools extension (go/cmd/sightmap/extension/content.js and resolver.js) has its own in-page extractProperties implementing the now-REMOVED grammar: inner_text/text_only/inner_html, bare CSS sub-selectors, transforms, and match:. It is a separate surface with no access to the Go matcher, embedded + loaded into Chrome by the browser daemon (extension_embed.go/extension_extract.go), so it was intentionally left out of PR #287. Decide + do one of: (a) delete the extension property extraction (panel loses property display), or (b) port the tree-closed resolution (text/attr=/PATH.prop/exists:PATH, resolved over the in-page component tree) into the extension. GATES the herd: do not call 3b7f shorn until this is resolved. Stale since the SEP-0010 spec merged (#285).

#### 2026-08-28T17:43:46Z

PR #291 open (branch sep-0010-extension, based on main - independent). DONE: ported resolver.js + inlined content.js copy to the four tree-closed forms (text/attr=/PATH.prop/exists:PATH); added firstDescendantEl/resolvePath/resolveExtract (descendant resolution via compound selector + el.contains, first in doc order, recursive for PATH.prop); removed inner_text/text_only/inner_html/raw-CSS/transforms/match:; updated types.js typedef. text = element textContent (extension impl-defined accessible text; SEP-0010 permits - no a11y tree in a content script). go build + node --check both files pass; no leftovers. Live in-panel verification is a manual follow-up. NOTE: pre-existing yak [sightmap-c8af](/sightmap/yaks/c8/sightmap-c8af.md) (shadow-pierce in old exists:/sub-selector extraction) is now SUBSUMED/obsolete - slaughter or reparent it.