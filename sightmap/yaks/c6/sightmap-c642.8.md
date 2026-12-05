---
id: sightmap-c642.8
title: Extract authoring DOM-scan (suggest + discover) — unify bespoke JS
status: shorn
type: task
priority: 2
created: '2026-07-24T21:12:34Z'
parent: sightmap-c642
depends_on:
- sightmap-c642.4
---

Factor the live DOM-scanning bespoke JavaScript into a shared `authoring` (scan) package over the browser connection: suggest (candidate-selector querySelectorAll scan + ranking) and discover (a[href] link/URL-pattern scan). These are the ONLY two commands with bespoke querySelectorAll JS.
NOTE: gap is NOT part of this — it uses no bespoke JS (ExtractComponents + MatchTree + T3 clustering), so it re-homes onto observe + coverage (.5/.7). sel-probe stays a sel/compquery consumer, not a DOM-scan.
