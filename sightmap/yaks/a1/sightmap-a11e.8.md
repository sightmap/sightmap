---
id: sightmap-a11e.8
title: coverage/discover should signal an over-general (catch-all) view route
status: hairy
type: feature
priority: 3
created: '2026-08-16T00:00:00Z'
parent: sightmap-a11e
tags:
- toolset
- coverage
---

The tooling half peeled from 5e77.3 (whose SKILL half — "keep routes specific"
guidance — shipped in #223). This is the toolset side of the same problem.

Finding (SFDC, 2026-08-15): a catch-all `route: /lightning/**` matches every page,
and nothing in the tools warns the author it's too broad — worse, `discover`
prints `✓ [ThatView]` (mapped/done) for structurally distinct pages purely because
the catch-all matched, affirmatively telling the author the opposite of the truth.
The skill guidance now tells the author to distrust that, but the tool should give
it something real to lean on.

Fix direction (either/both):
- `discover`/`coverage` flag a view whose route matches pages with divergent
  component sets ("view X matched N structurally distinct URLs" / a low
  component-overlap warning), OR
- soften `discover`'s `✓` when the only match was a catch-all whose per-page
  coverage swings wildly.

Toolset item (no a11e umbrella issue per Joel — peel a scrubbed individual
upstream issue if/when picked up, free of SFDC specifics). Related: 5e77.3 (skill
half, done).

---
▸ 2026-08-18 FILED upstream: https://github.com/sightmap/sightmap/issues/249
