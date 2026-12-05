---
id: sightmap-8dc2
title: Observe mid-interaction state (drag in progress)
status: hairy
type: feature
priority: 2
created: '2026-11-16T21:48:50Z'
parent: sightmap-cd4b
tags:
- browser
- plumb-pilot
---

J4 step 5 checks what shows DURING a drag (hint 'Ordered by priority', column highlight, no drop line). The only way was to background 'browser drag --steps 80' and race an eval against it. Want drag --hold-ms N (pause before release, so snapshot/screenshot can run), or a --snapshot-before-release / --screenshot-mid flag.

#### 2026-12-03T23:56:31Z

*tracker-design*

~12 checks need the pointer held mid-drag: `drag --hold` then `drag --release`, with expect in between.
