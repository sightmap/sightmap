---
id: sightmap-73f0
title: browser screenshot --full-page hung past 120s on a gallery page, and the session stayed wedged until stop + new profile
status: hairy
type: bug
priority: 2
created: '2026-11-18T01:28:01Z'
parent: sightmap-cd4b
tags:
- browser
- agent-pilot
---

Test-pilot light run s-1 (2026-11-17, 28 min in): `sightmap browser navigate 'http://localhost:5630/gallery.html?component=command-palette' && sleep 1 && sightmap browser screenshot --full-page --out /tmp/g1.png` never returned; Claude Code moved it to the background after 120 s. The agent stopped the task, ran `browser stop`, `pkill`ed the profile and started a new session on a fresh profile, then the same screenshot worked. Cost: about 2 min of wall time and four turns. The gallery page is a long scrolling page with portalled overlays rendered in place. Commands should time out with a message (which one is stuck, on what) rather than hang, and a stuck capture shouldn't wedge the session.
