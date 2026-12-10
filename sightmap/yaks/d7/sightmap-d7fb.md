---
id: sightmap-d7fb
title: device snapshots carry no resolved style (colour, font, corner radius), so a style layer has nothing to judge on iOS
status: hairy
type: task
priority: 3
created: '2026-12-10T00:23:50Z'
parent: sightmap-cd4b
tags:
- device
- agent-pilot
---

Found scoping the style layer for the iOS build (potemkin-1dfe).

sightkick's `.sightkick/style.yaml` judges computed style (`sightmap browser get/expect --prop style:PROP`, branch browser/computed-style 5db1af1b). `sightmap device` exposes frames and a few traits only: no colour, font size or weight, corner radius, padding. A native style layer needs those per element, resolved. The `mobile` viewport's analogue is the device size, chosen by `start --device`, not resizable.

Until then every `style/...` check is a declared environment skip on iOS (31 of 47 checks).
