---
id: sightmap-fcfc
title: 'browser run: a click on an external link opens a second tab and the rest of the script has no default tab'
status: hairy
type: bug
priority: 2
created: '2026-11-24T02:14:59Z'
parent: sightmap-cd4b
tags:
- browser
- plumb-pilot
---

#### 2026-11-24T02:15:22Z

*tracker-design*

In a run script, clicking a link that opens a new tab (target=_blank / window.open) leaves two tabs, and later steps fail 'no default tab'. A check had to stub window.open in eval. Want: run keeps driving the original tab (or a --stay flag on click), and reports the opened URL so it can be asserted (expect --opened URL).
