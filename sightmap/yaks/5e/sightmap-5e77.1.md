---
id: sightmap-5e77.1
title: authoring skill — add requests + request properties vocabulary
status: shorn
type: feature
priority: 2
created: '2026-08-15T17:30:00Z'
parent: sightmap-5e77
tags:
- authoring
- skill
---

Add authoring guidance for network entities to `skills/sightmap-authoring`:
- `requests:` entries (route/method/description/source) — how to identify a
  useful endpoint from live traffic and name it.
- request `properties:` extraction (SEP-0005): `field` dot-path into req/rsp
  body, `pattern` regex (RE2), headers, `transform` — and the "200 OK but body
  says declined" motivating story.
- When to declare a request vs. leave traffic unmapped (don't map static assets).

Fold in the cheap **a11e.4** command-reference doc fixes while editing:
- `gap --visible` → `--include-hidden`
- `sel-probe` arg order (`-- 'selector'` after flags)

Ground every example in verified output from the live SFDC run (real `/aura`
request + a real extractable field), not invented payloads.

#### 2026-08-18T15:12:44Z

Shorn: landed in PR #223 (merged, commit 31ae338 on main). Issue #222 closed.