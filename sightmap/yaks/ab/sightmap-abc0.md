---
id: sightmap-abc0
title: Add checkComponentProperties validation (dup names + extract grammar)
status: shorn
type: hairy
priority: 2
created: '2026-08-27T22:55:17Z'
tags:
- sightmap
- validation
- sep-0010
source: https://github.com/sightmap/sightmap/issues/284
---

sightmap validate has no component-properties[] checks (request/message props do). Add a checkComponentProperties pass symmetric with checkRequestProperties/checkMessageProperties: (1) error on duplicate property name within a component; (2) validate extract-mode grammar, rejecting unrecognized modes. Root cause behind the two FS-side fixes in cowpaths/mn#110124 (defensive dedupe + attr/exists typo heuristic) — landing this upstream lets those become defensive-only. Dup-name check is independent and landable now; extract-grammar check should track the SEP-0010 grammar and land after it settles. See issue #284.

#### 2026-08-28T16:16:35Z

SUBSUMED by PR #286: checkComponentProperties implements BOTH halves of issue #284 - duplicate property names AND extract-mode grammar validation (rejects inner_text/text_only/inner_html, bare CSS, mistyped attr/exists). Shear this yak and close #284 when #286 merges.