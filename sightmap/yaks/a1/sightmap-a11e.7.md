---
id: sightmap-a11e.7
title: multi-coverage conflates snapshot capture-dirs with views (phantom "global
status: shorn
type: bug
priority: 4
created: '2026-08-15T20:00:00Z'
parent: sightmap-a11e
tags:
- toolset
- coverage
---

`multi-coverage` treats each `snapshots/<dir>/` as a distinct VIEW. On the SFDC
re-test the corpus had two capture dirs for the SAME page — a stale
`snapshots/views/…snap` (from an earlier run when the view was named differently)
and the current `snapshots/home/…snap`. `multi-coverage` then reported ~25
Home-specific components as "Global candidates (appear in 2+ views) → add to
components.yaml." Following that advice would wrongly globalize Home-only cards.

So a stray same-page capture in a differently-named dir manufactures phantom
cross-page evidence. `multi-coverage`'s promotion signal is only trustworthy when
capture dirs map 1:1 to actual views.

Fix options: key the cross-view analysis on the capture's recorded `[View: NAME]`
header (not the directory name); and/or warn when two capture dirs resolve to the
same view/route. Low priority but it actively mis-advises. (Also: consider a
`capture`-side guard against writing a view's snaps under a non-matching dir.)

Housekeeping: a stale `.sightmap/snapshots/views/` dir is currently the trigger
on the SFDC corpus — safe to delete once we're done using it as the repro.

---
▸ 2026-08-16 Reparented 5e77.7 → a11e.7 (toolset bug belongs in the toolset herd).

---
▸ 2026-08-18T15:29:08Z

Consistency fix: parent field realigned to match the ID prefix (the intended herd per the reparent logs above). Tree is derived from the parent field, which had drifted from the ID.

---
▸ 2026-08-18 FILED upstream: https://github.com/sightmap/sightmap/issues/248

---
▸ 2026-08-21 SHORN — PR #256. Fix: multi-coverage now treats a capture dir as

a real view only when it matches a CURRENT corpus view by SnapBasename. Chose
basename-vs-current-corpus over header-identity because the renamed-dir repro's
stale capture records the OLD [View: NAME], so header grouping wouldn't merge
it; and capture only records the route PATTERN (not the live URL), so ViewForURL
re-resolution isn't available offline. Non-current dirs still show in the matrix
(marked "*") but are excluded from the global-candidate count, with a warning
naming them + their recorded header. Killed the phantom "appears in 2+ views"
promotion. Shared viewset.GroupByView left untouched (scoped to multi-coverage).
DEFERRED (not filed): the capture-side guard against writing a view's snaps
under a non-matching dir — reasonable follow-up if it recurs. Housekeeping note
about deleting the stale SFDC snapshots/views/ dir still applies on that corpus.
