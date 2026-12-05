---
id: sightmap-2298
title: expect --not-before counts from the step start, not from the previous action
status: hairy
type: feature
priority: 3
created: '2026-11-24T02:15:03Z'
parent: sightmap-cd4b
tags:
- browser
- plumb-pilot
---

#### 2026-11-24T02:15:26Z

*tracker-design*

expect --not-before MS measures from the start of the expect step, so 'spinner shows no earlier than 250 ms after the click' had to be an eval with its own clock. Want: --since-action (time from the previous action step) or a mark step.
