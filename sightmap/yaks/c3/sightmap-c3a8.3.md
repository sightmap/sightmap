---
id: sightmap-c3a8.3
title: Consolidate the vocabulary into the sightmap model package
status: shorn
type: task
priority: 2
created: '2026-08-11T00:24:25Z'
parent: sightmap-c3a8
depends_on:
- sightmap-c3a8.1
- sightmap-c3a8.2
tags:
- architecture
---

Make `sightmap` the single home for every type a consumer names.

- Move the corpus/result data types now in `match` into `sightmap`:
  `ComponentDef`, `Property` (-> `ComponentPropertyDef`), `ComponentMatch`,
  `Conflict`. Move the `comps` types (`ComponentNode`, `SelectorPart`, `Bounds`,
  tree helpers) in as well. Bring in the observed records from .2.
- Fold `comps` AND `sel` into `sightmap` too (both are effective leaves --
  `comps` imports nothing, `sel` imports only `comps`). `SelectorPart` is model
  data (the observed tree embeds it; `extract` builds it), and lint/validate
  already call `sel.ParseSightmapSelector`, so a separate `sel` would cycle once
  `SelectorPart` joins the model. After the fold `sightmap` imports NO internal
  package -- it is a self-contained leaf carrying the ATOMIC selector parse/match
  primitive; the composed NFA engine stays in `match` (see .4).
- Flip the `sightmap <-> match` edge: the model imports NO engine; `match`
  imports the model. Confirmed feasible — `sightmap`'s use of `match` is 107x
  ComponentDef + 10x Property + 5x ComponentMatch (all data), and `comps` is used
  only by matcher.go, which moves to `match` in .4.
- Renames per the naming model: `View` -> `ViewDef` (+ `ViewMatch`), `Property`
  -> `ComponentPropertyDef`, `RequestProperty` -> `RequestPropertyDef`.
- Coordinate with subtext PR1 (in review, reviewer jurassix): it adopts these
  types directly, so `match.ComponentDef` -> `sightmap.ComponentDef` is a
  find/replace on their adapter. Cheap now, annoying once their PR2 dual-read
  locks against the old path.

Note: this is types-only relocation + rename; the engine collapse is .4.

---
Selector pattern types: KEEP the existing names (`SelectorPart`, `ParsedSelector`)
-- the `CompoundSelector` rename was dropped (matches the downstream consumer's naming; less verbose). Chains
retained. Just fold them into the model alongside the atomic parse/match
primitive. The observed `Element` split is .2's; this is the pattern half. Matcher
signature becomes `Matches(el *Element, rule *SelectorPart) bool` (engine wiring
finishes in .4).

#### 2026-08-11T13:19:03Z

Slice 1 of .3 DONE (branch refactor/model-consolidation, commit dc12a42, PR #192
stacked on #191, green): the edge flip. ComponentDef/Property/ComponentMatch/
Conflict moved match -> sightmap (component.go); production sightmap no longer
imports match; match now imports sightmap. ~46 files (callers repointed
match.ComponentDef -> sightmap.ComponentDef, sightmap.NewMatcher ->
match.NewMatcher). Full build/vet/test + conformance + examples + gofmt green.

IMPORTANT boundary finding (.3 <-> .4): moving ComponentDef into sightmap forces
match -> sightmap, so the corpus Matcher WRAPPER (was sightmap/matcher.go) could
NOT stay in sightmap without a sightmap<->match cycle. It moved to match
(corpus_matcher.go) as match.Matcher/match.NewMatcher AS PART OF THIS SLICE --
i.e. .3 necessarily ate the "move the matcher engine to match" piece that was
nominally .4. So .4 is now JUST the API cleanup (collapse the redundant
MatchTree/ApplySightmap/FindConflicts front doors into one Matcher.Match/
Conflicts, matcher-per-family shape) -- the wrapper is already in match. Update
the .4 yak accordingly when it's picked up.

REMAINING slices of .3 (separate stacked PRs):
- Renames: View -> ViewDef (+ ViewMatch), Property -> ComponentPropertyDef,
  RequestProperty -> RequestPropertyDef.
- Fold comps + sel into sightmap (the bold single-package finish; makes sightmap
  the self-contained leaf carrying SelectorPart + the atomic parse/match
  primitive). Cycle-forced to move sel too.
- Coordinate with subtext PR1 (jurassix) on match.ComponentDef ->
  sightmap.ComponentDef in their adapter.

#### 2026-08-11T13:19:03Z

Slice 2 of .3 DONE (branch refactor/model-renames, commit c0e9a68, PR #193
stacked on #192, green): the renames. View -> ViewDef, Property ->
ComponentPropertyDef, RequestProperty -> RequestPropertyDef. All at once (partial
renames read as more confusing). Pure identifier rename -- json tags unchanged,
wire identical. View used gorename (semantic) to protect the user-facing
"[View: NAME]" snap-file header + CLI column labels; property renames were
word-boundary text renames (verified no string-literal hits). ViewMatch NOT added
(no producer yet). build/vet/test + conformance + examples + gofmt green.

REMAINING slice of .3: fold comps + sel into sightmap (the bold single-package
finish; SelectorPart + atomic parse/match primitive move in; sightmap becomes the
self-contained leaf). Then .3 is complete; .4 is just the Matcher API-doors
collapse (the engine wrapper already moved in slice 1).

HOUSEKEEPING FLAG (not mine to fix unilaterally): go/browser/tmp.yaml is a tracked
test artifact, and commit 0362ada (the SelectorString dedup on PR #191) accidentally
committed a modification to it via `git add -A go/`. PR #191 carries an unintended
tmp.yaml change. Should be reverted (and tmp.yaml probably gitignored). Flagged to
Joel; left #191 as-is pending his call since amending a pushed branch mid-review is
his decision.

#### 2026-08-11T13:19:03Z

Reconciliation: #190 and #191 MERGED to main. The tmp.yaml housekeeping flag is
RESOLVED -- go/browser/tmp.yaml (empty scratch, added only in the #191 dedup
commit) was excised by amending that commit + cascade-rebasing the stack, before
Joel merged #191.

.3 slices 1 (edge flip) + 2 (renames) were MERGED INTO ONE PR: #192 closed,
folded into #193, which now carries BOTH commits (edge flip, then rename) based
directly on main. Rationale (data-backed): the two changes touched 63% of the
same files and the combined diff (~405/417) is ~the same size as the two summed
(~426/438), so one PR with two commits is clearer than two stacked PRs that
re-touch the same files. Kept as two commits so the architectural edge-flip stays
reviewable on its own. Green on top of the new main (build/vet/test + conformance
+ examples + gofmt).

So .3 == PR #193 (edge flip + renames). REMAINING for .3: the comps+sel fold
(final slice). Then .4 is just the Matcher API-doors collapse.

#### 2026-08-11T13:19:03Z

Slice 3 (final) of .3 DONE (branch refactor/fold-comps-sel, commit cd295b0, PR
#194 stacked on #193, green): the comps+sel fold. comps (ComponentNode/Element/
SelectorPart/Bounds/tree helpers) and sel (ParseSightmapSelector/Matches/
MatchesNode/ParsedSelector) folded into sightmap; both packages DELETED. sightmap
now imports NO internal package -- a self-contained leaf. match + all consumers
import sightmap. 63 files, 531/617 (net -86). Two hazards handled: local var named
`sel` (only sel.<Func> rewritten, not sel.Tag/Id/...) and the comps.yaml fixture
string (only comps.<Type> rewritten). build/vet/test + conformance + examples +
gofmt green.

.3 COMPLETE. sightmap is the single, tool-free, self-contained home for the whole
vocabulary (defs + observed records + results + SelectorPart + atomic selector
primitive). Shearing.