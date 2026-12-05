---
id: sightmap-d402
title: browser get --as takes one field per call
status: hairy
type: feature
priority: 3
created: '2026-11-24T02:15:03Z'
parent: sightmap-cd4b
tags:
- browser
- plumb-pilot
---

#### 2026-11-24T02:15:27Z

*tracker-design*

get --as NAME stores one value; reading two props of one component takes two get calls (two round trips, and a race if the page changes between them). Want: --as for several props (get Q --prop a --prop b --as A,B) or JSON into one variable.
