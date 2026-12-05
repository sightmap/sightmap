---
id: sightmap-a11e.9
title: \"0 orphaned\" is vacuously satisfied by a global backstop — need a view-scoped modeled signal
status: shorn
type: feature
priority: 2
created: '2026-08-18T19:00:00Z'
parent: sightmap-a11e
tags:
- toolset
- coverage
---

The headline coverage metric ("N orphaned ✗/✓") is computed page-globally, so a
single global backstop component that matches a broad wrapper (e.g.
`AppShell: div.viewport`) can blanket every node to T2 and drive a BRAND-NEW,
entirely unmodeled page to "0 orphaned ✓". The metric says done when nothing
view-specific has been modelled.

## Ground truth (SFDC run-5, page 2)
Navigating to `/lightning/o/Account/list` reported "0 orphaned ✓" immediately —
only because the global `AppShell` backstop covered everything. The real
"is this view modelled?" signal was `[No view matched]` + a Guide containing only
globals. The agent itself flagged: "0-orphan is necessary but not sufficient."

## Fix direction
Report a VIEW-SCOPED coverage/modeled signal that excludes global backstops:
e.g. "view-local T1/T2 excluding globals", or a "this view contributed 0 new
components" warning, or split the headline into chrome-coverage vs view-coverage.
The tiers themselves are fine and pull their weight (conflict/0-match detection
caught a real double-match) — it's the derived orphan headline that misleads once
globals exist.

Related: a11e.8 (over-general route), a11e.7 (multi-coverage phantom views).
Part of the "stay open on the T012 coverage model" reconsideration.

---
▸ 2026-08-18 IMPLEMENTED (experiment/authoring-efficacy). observe/render.go:

writeChromeOnlyAdvisory prints a ⚠ after [Coverage] when a clean pass (T3==0,
non-empty) has ZERO view-scoped matches (every match ∈ GlobalComponentNames).
Two wordings: view-matched-but-0-components, and no-view-matched. Gated so real
orphans (✗) and blank pages (∅) are untouched. Unit tests in observe/format_test.go
(fires chrome-only; silent when a view-scoped comp matches). Live-verified on SFDC
Home with a chrome-only corpus (global div.viewport, no view): "0 orphaned T3 ✓"
now carries the advisory. Core done; broader "split chrome-coverage vs
view-coverage in the headline" left as possible future refinement. Efficacy TBD
in the next SFDC measurement run.

---
▸ 2026-08-18 EXTENDED into gap (commit 980f8ec): the chrome-only signal now also

fires from `gap` (its no-orphans path), fixing the run-6 false green where gap
said "✓ no orphaned" while --coverage warned. Shared via coverage.ViewScopedMatchCount
(used by both observe.writeChromeOnlyAdvisory and gap). Live-verified on SFDC with
the chrome-only corpus: gap now prints ✓ + the ⚠ advisory. gap and coverage agree.
