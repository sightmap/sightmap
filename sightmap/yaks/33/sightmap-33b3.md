---
id: sightmap-33b3
title: 'browser navigate/expect by view: address a page by its corpus view and route params, not a URL'
status: hairy
type: task
priority: 3
created: '2026-11-25T22:15:32Z'
parent: sightmap-cd4b
tags:
- plumb-pilot
---

#### 2026-11-25T22:15:33Z

*tracker-design*

Scripts write raw paths ('/team/WEB/cycles/14?latency=0') although the corpus names every view by route. Proposal: 'navigate --view Cycle number=14 [--query k=v]' builds the URL from the view's route pattern against the session origin; 'expect --view Cycle [--param number=14]' asserts the current view with a view-shaped failure; wait-for --view exists. Needs named route params (':number'); many corpora use '*'. Open: positional args for '*' segments; whether SEP-0025 query conditions feed the URL. Related: [sightmap-308e](/sightmap/yaks/30/sightmap-308e.md), [sightmap-3a5f](/sightmap/yaks/3a/sightmap-3a5f.md). Origin: compiled checks in a private eval, 1,000+ navigate lines across 390 scripts, every one a hand-built URL.
