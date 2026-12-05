---
id: sightmap-e2e0
title: Land 216 + recover closed 236 after 225/234 merged
status: shorn
type: bug
priority: 1
created: '2026-08-17T18:00:00Z'
tags:
- browser
- prs
---

Post-landing of 225 + 234 (both now on main; their branches deleted).
Remaining stack: 236 -> 237 -> 238 (native gh stack, likely #235).

Two problems:
- 216 (feat/browser-attach) reported conflicting with main in GH UI.
- 236 (clint/embed-browser-js) auto-CLOSED because its base branch
  clint/deepquery-shadow-order (234) was deleted on merge.

Children track each.

#### 2026-08-18T15:13:13Z

Shorn: both problems resolved. #216 rebased onto main + landed (the 'conflicting with main' UI complaint is gone); the closed-#236 embed-js work reached main via #239/#237/#238. e2e0.1 + e2e0.2 shorn.