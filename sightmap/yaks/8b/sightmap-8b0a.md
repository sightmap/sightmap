---
id: sightmap-8b0a
title: Revisit property extraction text filters
status: hairy
type: task
priority: 2
created: '2026-07-27T16:43:55Z'
tags:
- spec
---

This set is pretty weird and bespoke:
`first_word` | First whitespace-delimited token
`last_word` | Last whitespace-delimited token
`first_number` | First substring matching `\d[\d,.]*`
`first_dollar` | First substring matching `\$[\d,.]+`
`number` | Strip all non-digit, non-decimal characters
`slug` | Lowercase; spaces and underscores → hyphens; strip non-`[a-z0-9-]`

Especially crap like "first dollar". This whole subsystem could use a careful rethink.
