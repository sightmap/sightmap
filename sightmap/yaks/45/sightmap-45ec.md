---
id: sightmap-45ec
title: browser start after an unclean stop reopens the profile's old tabs
status: hairy
type: bug
priority: 2
created: '2026-11-16T21:48:54Z'
parent: sightmap-cd4b
tags:
- browser
- plumb-pilot
---

After the daemon terminal was killed, Chrome restored the profile's previous session: a fresh 'browser start' came up with 3 tabs on /inbox, so every command refused to run without --tab until I closed the extras with 'tabs close' (one restore came back again). Start should launch with session restore off (--restore-last-session off / --disable-session-crashed-bubble, or clear the profile's Sessions dir), or close every tab but its own. Different from [sightmap-20b0](/sightmap/yaks/20/sightmap-20b0.md) (stale .session adopting a foreign Chrome).
