---
id: sightmap-c5ad
title: 'Make validate strict: reject unknown/missing-required/unresolved-$ref corpora'
status: shorn
type: bug
priority: 2
created: '2026-07-26T16:35:34Z'
depends_on:
- sightmap-f9b9
- sightmap-2c50
- sightmap-9b01
tags:
- validate
- corpus
- loudness
source: https://github.com/sightmap/sightmap/issues/38
---

Today 'validate' silently accepts corpora the published JSON Schema rejects, so invalid maps ship with a green check. Make it enforce the schema loudly: reject unknown/typo'd fields (top-level and nested, e.g. 'memroy:'), require the schema-required fields (version, component name + selector), and error on an unresolved $ref (ref-unresolved). The circular-$ref CYCLE GUARD (which currently hangs) is tracked separately in [sightmap-a6c1](/sightmap/yaks/a6/sightmap-a6c1.md); this yak adds the ref-unresolved + strict-field + required-field checks and the duplicate view/component merge warnings. Depends on [sightmap-f9b9](/sightmap/yaks/f9/sightmap-f9b9.md) for the unknown-key policy decision (hard-reject vs reserved vendor-extension namespace). Part of the loudness arc ([sightmap-0fb8](/sightmap/yaks/0f/sightmap-0fb8.md)).

#### 2026-07-27T15:48:53Z

SPLIT: Part 1 (this PR) = required-field ERRORS (component missing selector/name) + ref-unresolved ERROR — the two silent LOADER DROPS the eval hit (loader currently returns nil silently at loader.go L338 unresolved-ref and L345 missing name/selector). Both ride the #71 severity model. Also add view-name-required (validate-side; route already checked). Part 2 (DEFERRED) = unknown-field WARNINGS: blocked on schema reconciliation (2c50 properties SEP + url: decision), because properties/extract/transform/url are 'unknown' to the schema today but the skill REQUIRES them and we intend to bless them — warning now would fire on fields we're about to legitimize. version-required also folded into part 2 (needs a test/corpora audit). The duplicate merge-warnings originally listed here shipped in #71 (fd94).

#### 2026-07-27T16:14:28Z

Part 1 (missing-required + unresolved-ref errors) SHIPPED in #72. Remaining = unknown-field WARNINGS only, now blocked on 2c50: can't warn on unknown fields until the schema includes the fields we intend to bless (properties/extract/transform via 2c50; url via 0d1d/f9b9), else the warning fires on legit fields.