---
id: sightmap-ba27
title: CDP screenshot can hang indefinitely on a long-lived session; want capture
status: hairy
type: bug
priority: 2
created: '2026-07-31T21:46:33Z'
tags:
- browser
- screenshot
- reliability
source: https://github.com/sightmap/sightmap/issues/133
---

#### 2026-12-22T21:51:02Z

*yak-tidy-2212*

Merged in [sightmap-73f0](/sightmap/yaks/73/sightmap-73f0.md): `screenshot --full-page` hung past 120 s on a gallery page and the session stayed wedged until stop and a new profile, although each capture attempt is bounded at 15 s with a JPEG retry. So the hang is outside the bounded call.
