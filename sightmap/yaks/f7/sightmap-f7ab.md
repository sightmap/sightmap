---
id: sightmap-f7ab
title: browser navigate with a path after a cross-origin start silently stays put
status: hairy
type: bug
priority: 3
created: '2026-11-21T22:24:16Z'
parent: sightmap-cd4b
tags:
- plumb-pilot
---

#### 2026-11-21T22:24:34Z

*tracker-design*

Session started at http://localhost:6810/inbox; a later 'navigate /team/WEB/cycles?latency=0 --settle' left the page on /inbox (second relative navigate after the first); the absolute URL worked. Expected: resolve against the current origin, or fail loudly. Seen 2026-11-21 smoke-testing the pre-pass binary.
