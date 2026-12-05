---
id: sightmap-a11e.5
title: stats inventory omits the messages count
status: shorn
type: bug
priority: 4
created: '2026-08-15T17:45:00Z'
parent: sightmap-a11e
tags:
- authoring
- toolset
---

`sightmap stats` totals list Views / Components / Requests / Properties / Memory
but NOT Messages, even with a valid `messages:` def present (verified live on
SFDC: added one `DeprecatedChartApi` message, `validate` clean, `stats` still
shows no Messages line). The SEP-0006 entity is invisible to the offline
inventory.

Fix: add a `Messages` line to the `stats` totals (and, once message defs can be
view-scoped or otherwise attributed, wherever the per-view table would reflect
them). Small — mirror the existing Requests/Properties counters. Sibling of
a11e.3 (stats per-view attribution), same command.

---
▸ 2026-08-18 SHORN — PR #246 (fix/stats-count-messages). Added Messages to stats

totals + --json contract; updated the published-field-set test. Left atlas
StatCounts unchanged (separate surface).
