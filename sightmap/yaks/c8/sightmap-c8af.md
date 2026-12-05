---
id: sightmap-c8af
title: '''Extension overlay: pierce shadow in exists:/sub-selector paths + de-dup extraction'
status: dead
type: feature
priority: 3
created: '2026-08-18T15:13:01Z'
tags:
- shadow-dom
- toolset
- selectors
source: https://github.com/sightmap/sightmap/issues/224
---

Deferred follow-up from 9c0f / PR #225. The in-browser extension overlay (content.js/resolver.js) resolves its target element shadow-aware, but its exists:/sub-selector extraction paths are still light-DOM only, and that extraction JS is DUPLICATED (also mirrored in observe/properties.go). Bring the overlay to shadow parity with the shared DeepQueryJS resolver and de-duplicate the extraction JS across the two runtimes. Also: the sel-probe divergence-warning wording could still name shadow as a cause for any residual model-gap divergence.
