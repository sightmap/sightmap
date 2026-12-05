---
id: sightmap-b1d5
title: Post-merge CI breakage on in-flight browser PRs
status: shorn
type: bug
priority: 1
created: '2026-08-17T16:00:00Z'
tags:
- browser
- ci
---

After landing several PRs (233, 229 to main; 232 folded into 216) two branches
are red:
- PR 216 `feat/browser-attach` — go tests deadlock (Collector.Stop wg.Wait).
- PR 225 stack (`fix/selectors-through-shadow` -> 234 -> 236 -> 237 -> 238) —
  doc-sync check failing.

Children track each fix.
