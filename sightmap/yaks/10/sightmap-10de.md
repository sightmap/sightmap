---
id: sightmap-10de
title: 'Component queries: an occurrence index can''t be followed by a descendant (''X#3 Y'')'
status: hairy
type: feature
priority: 3
created: '2026-11-24T02:15:00Z'
parent: sightmap-cd4b
tags:
- browser
- plumb-pilot
---

#### 2026-11-24T02:15:23Z

*tracker-design*

'CommentCard#3 Reaction' is rejected: an occurrence index ends the query. Needed to address a part inside the Nth of several identical components; checks fell back to eval. Want: #N allowed mid-query, applying to the compound before the combinator.
