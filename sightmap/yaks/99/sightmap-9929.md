---
id: sightmap-9929
title: Show keyboard focus in snapshots (or a 'browser focus' query)
status: hairy
type: feature
priority: 3
created: '2026-11-16T21:48:51Z'
parent: sightmap-cd4b
tags:
- browser
- plumb-pilot
---

Keyboard journeys (J2 Tab order to the Priority pill, J8 focus stays on WEB-120 after Esc, J6 reply box focused) needed repeated browser eval of document.activeElement and closest([data-component]). The snapshot doesn't mark the focused node. Want a focused=true marker on the focused component (and the nearest named ancestor when the focused element itself is unnamed), or 'browser focus' printing the component path. Related but different: [sightmap-662e](/sightmap/yaks/66/sightmap-662e.md) (checkFocused).
