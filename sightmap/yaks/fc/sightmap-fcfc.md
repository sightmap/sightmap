---
id: sightmap-fcfc
title: A click that opens a new tab leaves later commands with no default tab
status: hairy
type: bug
priority: 2
created: '2026-11-24T02:14:59Z'
parent: sightmap-cd4b
tags:
- browser
- agent-pilot
---

#### 2026-11-24T02:15:22Z

*agent*

In a run script, clicking a link that opens a new tab (target=_blank / window.open) leaves two tabs, and later steps fail 'no default tab'. A check had to stub window.open in eval. Want: run keeps driving the original tab (or a --stay flag on click), and reports the opened URL so it can be asserted (expect --opened URL).

#### 2026-12-22T21:53:09Z

*yak-tidy-2212*

Reframed: not specific to `browser run` (which is slated for retirement on [sightmap-afb5](/sightmap/yaks/af/sightmap-afb5.md)); any command fails with "no default tab" once a click opens one.
