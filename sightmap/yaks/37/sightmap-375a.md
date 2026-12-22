---
id: sightmap-375a
title: 'browser --help: document fill --clear'
status: dead
type: docs
priority: 4
created: '2026-11-05T17:22:12Z'
tags:
- browser
- cli
- docs
---

`sightmap browser fill` appends to a non-empty input by default; `--clear` replaces it. The flag exists and is in the usage error (`browser fill [--clear] (COMPONENT-ID | 'ComponentQuery') VALUE`) and in the browser skill, but `sightmap browser --help` still lists `fill COMPONENT-ID VALUE` without it (checked on `main` at 1e5967e).

Fix: show `fill [--clear] COMPONENT-ID VALUE` in the `browser` help, with a word on the append default. The original report (homedepot's search box, `drill` + `fill ... refrigerator` giving `drillrefrigerator`) was this discoverability gap, not missing behavior.

#### 2026-12-22T21:50:55Z

*yak-tidy-2212*

Obviated: `fill` replaces the value by default since #555, so there is no append mode for `--clear` to explain.

#### 2026-12-22T21:50:56Z

*yak-tidy-2212 · kind: move · from: hairy · to: dead · thread: ksQQra4Mqt-1RaqlOPxk4d5HZJLOAMg8P5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> dead
