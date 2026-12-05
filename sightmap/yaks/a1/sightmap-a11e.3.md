---
id: sightmap-a11e.3
title: stats per-view attribution shows 0 components for flat globals
status: shorn
type: bug
priority: 4
created: '2026-08-15T17:00:00Z'
parent: sightmap-a11e
tags:
- authoring
- toolset
---

`sightmap stats` on the SFDC corpus reports `Components 13` in the totals, but the
per-view table shows:

```
 View          Route          Components  Requests
 LightningApp  /lightning/**           0         0
```

and the footer reads "13 distinct components (per-view rows sum to 0)."

Flat GLOBAL components (declared at the corpus root, not nested under a `views:`
entry) aren't attributed to any view row, so the per-view table reads as empty
even when the page is well covered. For an author reading coverage this is
confusing — it looks like nothing is mapped to the only view.

## Decide the right presentation
- A dedicated "(globals)" row, or
- count globals against every view they could match, or
- at least a clearer footer than "rows sum to 0".

LOW / mostly cosmetic, but it muddies the coverage story that the from-scratch
authoring loop leans on.

---
▸ 2026-08-18 FILED upstream: https://github.com/sightmap/sightmap/issues/250

---
▸ 2026-08-21 SHAVING. Decision: dedicated `(global)` row (option 1) + clearer

footer (option 3). Globals apply to every view (Corpus.ComponentsForRoute), so
attributing them to one view row would lie; a leading `(global) · (all views)`
row shows the count honestly and makes the rows reconcile with the total.

---
▸ 2026-08-21 SHORN — PR #255 (bundled with a11e.10). Implemented as a

CLI-only presentation change: the global counts are derived in printStats from
the corpus (len(GlobalComponents)/len(Requests)) and passed in, NOT added to
Stats/Totals — keeps the `stats --json` published field set stable (the
PublishedFieldSet contract test stays green). Footer now singular-aware and
explains the globals; the confusing "per-view rows sum to 0" line is gone.
Test updated to assert the `(global)` row + footer via whitespace-collapsed
matching (robust to the widened route column).
