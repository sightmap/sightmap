---
id: sightmap-c642
title: 'sightmap CLI teardown: separate by domain + extract reusable libraries'
status: shorn
type: task
priority: 1
created: '2026-07-24T21:11:50Z'
---

Umbrella for a big pre-users refactor of the go/ CLI. Zero users today, so we hack freely now while it is cheap.

Goals:
1. Separate snapshot (browser-use / observe) from capture (authoring / persist) — the OOTB novelty-gate behavior is surprising. Do this EARLY so we can resume testing the browser tooling.
2. Reorganize functionality by domain instead of a 10.5k-LOC main package. Working taxonomy (need not be this fine-grained):
   - Browser management: start/stop/status, extension serve.
   - Browser use: tabs, interactions, snapshot/screenshot, devtools (network/console/exceptions).
   - Live authoring: capture, suggest, sel-probe, iterate, gap, discover.
   - Offline sightmap tools: validate, lint, (multi-)coverage, report, search, sel-check, novelty, prune.
   - Skills.
3. Extract low-level functionality into reusable Go library packages with real interfaces, so callers (e.g. Subtext) can own the browser lifecycle and reuse a single loaded corpus session. Kill duplication like cmd_browser_query re-running sightmap.NewSession(), and cmd_suggest bundling flag-parse + browser-connect + bespoke DOM JS in one func.
4. Machete pass: delete migrate-* commands, anything marked deprecated, the dump alias, and sweep stray local yak-ref tokens from code/docs/skills.

Currently: cmd/sightmap is ~10.5k LOC in package main; cmd_snapshot.go alone is 1147 LOC and holds shared coverage/parentMap/orphanSlot/property-extract machinery. Existing libs: sightmap, browser, match, comps, compquery, extract, render, sel (probe is tiny; docs is empty).
