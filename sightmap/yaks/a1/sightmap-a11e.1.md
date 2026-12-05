---
id: sightmap-a11e.1
title: snapshot renders an empty component tree despite matches (breaks the authoring
status: shorn
type: bug
priority: 2
created: '2026-08-15T17:00:00Z'
parent: sightmap-a11e
tags:
- authoring
- toolset
- render
---

On salesforce.com Lightning Home, `sightmap snapshot` prints a
`--- component tree ---` header with NOTHING beneath it, even though the same
run's `[Guide]` block lists 13 matching components and `[Coverage]` reports
143 interactive nodes / 8 T1 / 135 T2 / 0 orphaned. The tree was also empty when
written to `--out`/`--tree-out`, despite a ~528 KB tree JSON existing.

Impact (HIGH): the skill's central authoring loop is "read the annotated tree,
find the `[ComponentName prop=…]` lines, label the orphans." With an empty tree
render, the author can only work from `--coverage` clusters — the primary
feedback surface is silently gone. This directly undercuts toolset efficacy for
from-scratch authoring, which is exactly what we're trying to measure.

## Repro
- Binary: `~/go/bin/sightmap` (or `/tmp/sm-full/sightmap`) — full-stack build.
- Daemon serving `sites/salesforce.com/.sightmap`, attached to Chrome on CDP :9999.
- `sightmap snapshot --tab <id> --sightmap-dir .sightmap` → Guide + Coverage
  populate, tree section blank.

## Suspicions / next steps
- Likely a render (`go/render`) or cmd_snapshot text-tree path issue, NOT a match
  failure (matches clearly resolve — see Guide/Coverage).
- Determine whether it's SFDC-specific (very large / deeply shadowed tree) or a
  general regression: reproduce on a small owned-Chrome test site and on one of
  our normal test corpora (vividseats/homedepot).
- Check whether the tree JSON is well-formed but the text renderer drops it, vs.
  the tree being empty at serialization time.

---
▸ 2026-08-18 RE-CONFIRMED on run-6 (experiment/authoring-efficacy binary): the

annotated component tree renders EMPTY for matched Lightning views — `snapshot`
prints "--- component tree ---" then nothing, straight to [Coverage], in BOTH
stdout and --out. The measurement sub-agent called this "the most confusing,
lowest-value moment" and its #1 friction: the one output that shows [Component
prop="val"] inline was unavailable, forcing property QA through N separate
`wait-for --component` round-trips. NOTE: the earlier local fix branch
`fix/render-invisible-subtree` is GONE (never committed / lost) — needs
re-derivation. Handoff described the fix as render.go decide(): an invisible node
→ makeTransparent, not dropNode, so an invisible <html>/shell ancestor doesn't
nuke the whole subtree. This is now the top next fix for the efficacy branch.

---
▸ 2026-08-18 FIXED — RECOVERED the lost fix. The commit wasn't gone: reflog

showed the original (70316c4) had been cherry-picked onto integration/full-stack
as 1e47e30; it just never reached main (v0.25.0 shipped without it, so the
experiment branch off v0.25.0 lacked it). Cherry-picked 1e47e30 -x onto
experiment/authoring-efficacy (69bd723) — brings render.go decide() (invisible
node → makeTransparent not dropNode), render_test.go, and the changeset. Build +
render tests pass. Live-verified on SFDC Home: the annotated component tree now
renders fully with inline props ([GlobalSearch label="Search"],
[NotificationsButton "Notifications"], the whole nav tree) instead of blank.
NOTE for landing: this fix + changeset should go to main proper (it's currently
only on integration/full-stack and now this experiment branch).
