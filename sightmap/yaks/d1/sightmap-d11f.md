---
id: sightmap-d11f
title: Narrow expect to one wait (predicates in the query), fold wait-for into it
status: shaving
type: task
priority: 2
created: '2027-01-01T20:34:22Z'
parent: sightmap-afb5
tags:
- browser
- cli
---

Part 2 of [sightmap-afb5](/sightmap/yaks/af/sightmap-afb5.md). `expect` becomes: until QUERY holds, or is gone, or has N matches, optionally for D ms, within T ms, optionally with a page-path check; fail with want/saw. Predicates are written in the query and parsed and evaluated in one place (compquery), so `--prop` goes, and with it `--text`, `--no-text`, the list flags, `--request`/`--body-has`/`--since`, `--console*`, `--storage*`, `--session`, `--clipboard`, `--title`, `--query`. `wait-for` folds into `expect`. Joel, 2026-12-22: one predicate syntax, one implementation. Needs the query to reach what `--prop` reads today (visible, box, computed style, ancestor properties, the value, absent/present); sightkick folds its props into the query in [the sightkick side](/sightmap/yaks/af/sightmap-afb5.md).

#### 2027-01-01T20:40:52Z

*poppy-design · kind: move · from: hairy · to: shaving*

moved: hairy -> shaving
