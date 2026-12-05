---
id: sightmap-ded6
title: Default the headless browser window to a desktop size
status: hairy
type: bug
priority: 3
created: '2026-07-27T23:46:02Z'
tags:
- browser
- daemon
- ux
---

The headless Chrome session starts at ~756px wide, which is below common responsive breakpoints (e.g. 768px), so apps render in MOBILE layout: nav/sidebars collapse off-canvas, elements get repositioned, and 'browser click' then (correctly) refuses genuinely-off-viewport targets with 'could not be scrolled into the viewport'. Agents driving a desktop app hit false-looking refusals and a layout that doesn't match what a human sees. Fix: default the headless window/viewport to a desktop size (e.g. 1440x900) on 'browser start', and/or document 'browser tabs resize W H' prominently. Discovered while validating SPA nav against Plane (had to resize to 1440x900 to reach the desktop sidebar).
