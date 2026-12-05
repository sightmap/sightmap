---
id: sightmap-5a4e
title: 'browser eval: top-level const/let collide across calls'
status: hairy
type: bug
priority: 3
created: '2026-11-16T21:48:53Z'
parent: sightmap-cd4b
tags:
- browser
- plumb-pilot
---

Each browser eval runs in the page's shared global scope, so a probe with 'const a = ...' fails on the second call: SyntaxError: Identifier 'a' has already been declared. Workaround: wrap every probe in an IIFE. Fix: wrap the expression (as Playwright's evaluate does), or call Runtime.evaluate with replMode: true, which allows redeclaration. Fairness note: check playwright-cli eval's behavior before round 1.
