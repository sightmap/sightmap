---
id: sightmap-be35
title: 'Extract-grammar asymmetry: generator accepts inner_text/text_only, sightmap lib rejects them'
status: shorn
type: bug
priority: 3
created: '2026-09-01T23:15:46Z'
parent: sightmap-5a89
tags:
- parity
---

sightkick generator/internal/gen/compile.go accepts extract modes: text | inner_text | text_only | attr=NAME | PATH.prop. But sightmap validate rejects inner_text/text_only ('unrecognized extract mode text_only (expected text, attr=NAME, PATH.prop, or exists:PATH)'). So an author CANNOT use text_only/inner_text to pull a role-less span's text (e.g. FareOption cabin from .body) in a corpus that must pass sightmap validate, even though the generator would compile it. Fix: add inner_text/text_only to the sightmap spec+lib (validate/snapshot/coverage), OR drop them from the generator. Related to [sightmap-a3c7](/sightmap/yaks/a3/sightmap-a3c7.md) — text_only would be the clean fix for role-less card fields.

#### 2026-09-02T03:01:25Z

DONE (fix in sightkick). Generator now rejects inner_text/text_only with compile.extract-mode (error, matching sightmap validate) since A1 made text yield rendered node text on both sides. Runtime + IR kind type dropped the dead innerText/textOnly kinds + directText helper. Generator + 30 runtime tests green; jetblue IR byte-identical (corpus used 0 aliases). Committed in sightkick (local).