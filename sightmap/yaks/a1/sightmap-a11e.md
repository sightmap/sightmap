---
id: sightmap-a11e
title: 'sightmap authoring toolset: bugs and ergonomics'
status: hairy
type: feature
priority: 3
created: '2026-08-15T17:00:00Z'
tags:
- authoring
- toolset
- skill-evaluation
---

Umbrella for concrete tooling/doc defects found when running the
`sightmap-authoring` + `sightmap-browser` skills FROM SCRATCH against a live
salesforce.com Lightning app (attached-mode daemon on a logged-in Chrome via
CDP :9999, 2026-08-15). These are the "does the toolset actually work when handed
to an agent with no prior corpus" findings.

Distinct from the SKILL-CONTENT gaps (no `requests:`/`messages:`/page-identity
vocabulary, class-selector guidance, etc.) — those belong to the spec-additions
skill update, tracked separately.

Provenance: a two-iteration authoring pass DID reach the skill's `0 orphaned ✓`
exit on Lightning Home (4 → 13 components, validating), but tripped each of these
tool/doc issues along the way. Filed in shaving because we want to fix them
sooner rather than later, to get cleaner data on toolset efficacy for
from-scratch authoring.

Children (toolset bugs & ergonomics):
- a11e.1 — snapshot renders an empty component tree (FIXED — branch fix/render-invisible-subtree, unmerged)
- a11e.2 — gap/suggest yield zero hints on attribute-less (hashed-id/class-only) DOM
- a11e.3 — stats per-view attribution shows 0 for flat globals
- a11e.5 — stats inventory omits the messages count
- a11e.6 — CLI result-focusing flags inconsistent across commands (was 5e77.5)
- a11e.7 — multi-coverage conflates capture-dirs with views (was 5e77.7)
- a11e.8 — coverage/discover should signal an over-general catch-all route (tooling half of 5e77.3)

(a11e.4 — skill-doc fixes — reparented to 5e77.8, the skills herd.)

---
▸ 2026-08-16 REFRAMED as THE toolset herd (was "efficacy fixes from the

from-scratch run"). Absorbed the toolset children that had accreted under 5e77
(5e77.5→a11e.6, 5e77.7→a11e.7) plus a11e.8 (the tooling half of 5e77.3); handed
a11e.4 (skill-doc) to the skills herd (5e77.8). NO umbrella issue — per Joel the
SFDC/third-party site-suite work stays private; peel a scrubbed individual
upstream issue per bug if/when picked up.

---
▸ 2026-08-18 FORMALIZED. Shorn children shipped as PRs: a11e.1 render (#244),

a11e.2 gap/suggest/explain + a11e.9 chrome-only coverage (#245), a11e.5 stats
messages (#246). Remaining children filed as scrubbed upstream issues (deferred,
not fixed): a11e.6 #247, a11e.7 #248, a11e.8 #249, a11e.3 #250, a11e.10 #251.
Herd is now fully projected to GH; nothing left to actively shave here.

---
▸ 2026-08-21 QUICK BATCH SHORN. a11e.3 (#250, stats globals row) + a11e.10

(#251, capture first-baseline message) landed together as PR #255. a11e.10 was
resolved as a message+doc fix, not a gate-logic bug — the first capture always
writes; the wording just read like a refusal. Remaining children: a11e.7 (#248,
multi-coverage dir-vs-view — next, own PR) and the two meatier ones after a
design pass: a11e.6 (#247, devtools get/list --tab + index parity) and a11e.8
(#249, over-general catch-all route signal).

---
▸ 2026-08-21 a11e.7 SHORN — PR #256 (multi-coverage excludes stale/renamed

capture dirs from the global-candidate analysis, keying "real view" on current
corpus SnapBasename). Three PRs now open for this herd: #255 (a11e.3 + a11e.10),
#256 (a11e.7). ONLY the two meaty ones left, both parked for a design pass with
Joel: a11e.6 (#247, devtools get/list --tab + get/list index parity) and a11e.8
(#249, over-general catch-all route signal / component-set divergence heuristic).
Once those land, shear this umbrella.

---
▸ 2026-12-22T22:18:26Z [yak-tidy-2212]

Renamed 2026-12-22: now the one umbrella for authoring-toolset findings from any dogfooding run (SFDC first; [sightmap-5a89](/sightmap/yaks/5a/sightmap-5a89.md), from jetblue.com, merged in). The description below is the original SFDC provenance.
