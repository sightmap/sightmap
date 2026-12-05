---
id: sightmap-4d89
title: 'browser navigate --settle hangs on a same-document #hash change (no load event)'
status: hairy
type: bug
priority: 2
created: '2026-11-24T02:14:58Z'
parent: sightmap-cd4b
tags:
- browser
- plumb-pilot
---

#### 2026-11-24T02:15:21Z

*tracker-design*

navigate URL#hash to the same document with --settle never returns: no load event fires for a fragment change, so the settle wait blocks until timeout. Workaround was navigating away first. Want: detect same-document navigation (CDP Page.navigatedWithinDocument) and treat it as settled once the page is quiet.
