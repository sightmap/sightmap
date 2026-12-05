---
id: sightmap-a13e
title: 'browser start chained with tabs resize: resize says ''Start a session first'' while the daemon is coming up'
status: hairy
type: bug
priority: 3
created: '2026-11-18T01:28:00Z'
parent: sightmap-cd4b
tags:
- browser
- agent-pilot
---

Test-pilot light run s-1 (2026-11-17): `sightmap browser start --detach --headless ... && sightmap browser tabs resize 1280 800 && sightmap browser wait-for ...` printed 'Start a session first: sightmap browser start' twice and 'no content tab open at localhost:49272', though start had succeeded. The agent had to re-run the follow-up commands in another turn. `start --detach` should return only once the daemon and its first tab accept commands, or the follow-ups should wait briefly for a starting session instead of failing.
