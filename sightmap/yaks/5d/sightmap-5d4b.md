---
id: sightmap-5d4b
title: 'expect/get: computed style reads (color, font-weight, opacity, font-style) by query'
status: hairy
type: feature
priority: 2
created: '2026-11-24T02:15:02Z'
parent: sightmap-cd4b
tags:
- browser
- plumb-pilot
---

#### 2026-11-24T02:15:25Z

*tracker-design*

46 eval lines in 32 of ~ 390 checks read getComputedStyle: muted vs normal text colour, red destructive item, semibold title, reduced opacity while saving, italic, accent chip. Want: a style property source in the corpus (from: dom.style, path: color) and/or expect --style color~=..., with colour comparisons that tolerate format (rgb vs hex) and a 'muted relative to' helper perhaps later. Rank: the largest tool-side eval group after attributes and text.

#### 2026-12-03T23:56:30Z

*tracker-design*

Count now ~72 checks with computed-style eval steps.
