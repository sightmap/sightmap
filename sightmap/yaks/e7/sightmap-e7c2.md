---
id: sightmap-e7c2
title: Authoring-efficacy experiments (branch experiment/authoring-efficacy) — research
status: hairy
type: feature
priority: 2
created: '2026-08-18T19:00:00Z'
tags:
- authoring
- toolset
- skill-evaluation
- experiment
---

Thin research-log / umbrella for a deliberate round of tooling + skill
experiments, dogpiled on one throwaway branch (`experiment/authoring-efficacy`,
cut off `main`/v0.25.0), measured by re-running the SFDC from-scratch authoring
pass in a sub-agent and scoring the resulting corpus against GROUND TRUTH.
Winners get teased back apart into focused PRs later; losers get reverted. Spans
both herds — toolset (a11e) and skills (5e77) — so it lives on its own rather
than under either.

Skill iteration is wired for a tight loop: `~/.agents/skills/sightmap-{authoring,
browser}` are now symlinks to the repo's canonical `skills/` on this branch, so
editing canonical is immediately live for measurement sub-agents (installed
copies backed up at /tmp/installed-*-backup).

## Measurement runs
- run-4 (2026-08-16, pre-experiment): 2 views / ~28 comps / 3 reqs / 2 msgs.
  Seeded with a `/lightning/**` catch-all view (inherited from starter).
- run-5 (2026-08-16, cold start on integration/full-stack binary): 2 views / 49
  comps / 4 reqs / 3 msgs / 43 props. NO catch-all (global chrome hoisted to
  root instead). Backed up at /tmp/sfdc-corpus-run4 (the on-disk name is stale;
  it holds run-5). Lab-notebook returned; findings folded into a11e.*, below.

## Ground-truth completeness gaps found by eyeballing run-5 vs the live page
(2026-08-18, verified live via shadow-piercing `browser eval` on Home):
1. Embedded "Accounting Dashboard" card = a SAME-ORIGIN iframe
   (`/desktopDashboards/dashboardApp.app`), 842x798, **730 inner elements**, none
   captured — snapshot never descends into child frames. → yak [sightmap-1f4a](/sightmap/yaks/1f/sightmap-1f4a.md).
2. `HomeCard: article.forceBaseCard` matches all 7 cards with NO discriminating
   property, so every card collapses to an indistinguishable `[HomeCard]` node.
   The 7 cards DO have distinct header titles (verified). run-4 had the title
   extract; run-5 regressed. → yak [sightmap-d5b0](/sightmap/yaks/d5/sightmap-d5b0.md).

## Experiment levers (prioritised)
- Bundle 1 (cheap/high-confidence, skill): sibling-container disambiguation
  guidance (d5b0). 
- Bundle 2 (the root-cause lever, tool): per-node selector-candidate dump so
  agents stop hand-mining tree JSON (a11e.2 / dc26 / #49). Hypothesis: fixes the
  "full pass then instrument a subset" behaviour AND de-vacuums coverage.
- Bundle 3 (capture fidelity): iframe descent (1f4a) — design Q: default-on vs
  opt-in vs depth-capped (730 els would bloat snapshots).
- Honest-coverage: 0-orphaned is vacuous once a global backstop exists (a11e.9);
  over-general route signal (a11e.8).
- Try turning gap/suggest off entirely to see if it even changes behaviour on
  hook-poor DOM (they already return nothing there).

No upstream issue — SFDC stays private; peel scrubbed individual issues per
landed change.

---
▸ 2026-08-18 First experiment batch built + committed on experiment/authoring-efficacy

(3 focused commits, code only; teasable-apart later):
- 3b2b96b skills: per-instance discriminator rule (Bundle 1 / d5b0 thread 1).
- 509a38e coverage/gap: generalized selector-candidate generation (Bundle 2 / a11e.2).
- bc8e2f9 coverage: chrome-only "0 orphaned" advisory (a11e.9, shorn).
Skill loop live via symlinked ~/.agents/skills. Local binary ~/go/bin/sightmap
rebuilt (has all three). Daemon can stay on the old binary — rendering is
CLI-side (verified), daemon only proxies CDP.
LIVE-VERIFIED on SFDC Home:
- gap: 139 orphans, every cluster now emits ranked candidates + container hook
  (was uniformly dead-ended).
- coverage advisory fires on a chrome-only corpus ("0 orphaned ✓" + ⚠).
NEXT: single SFDC from-scratch measurement run (sub-agent) to score Bundle 1+2
against ground truth (card discriminators? gap-driven comprehensiveness? honest
coverage stopping premature "done"?). iframe descent (1f4a) deferred by decision.

---
▸ 2026-08-18 MEASUREMENT run-6 (bare cold start, all 4 fixes live, unbiased

prompt identical to run-5). Result: all four fixes validated by agent behaviour +
testimony.
- gap generalization (a11e.2): agent called gap's "→ selector hints THE single
  highest-leverage output" — handed it #oneHeader, one-appnav, .slds-utility-bar,
  one-app-nav-bar-item-root. Structure was ~ONE pass. The run-5 Python-mining of
  the 527KB tree JSON did NOT recur. (Directly answers the full-pass-then-subset
  question: subset behaviour was largely downstream of weak discovery.)
- honest coverage (a11e.9): agent called the chrome-only advisory "the best
  signal of the whole exercise" — on Accounts it correctly said "no view modeled
  this page… 0 orphaned reflects the global backstop," preventing the premature
  "done" that misled run-5.
- disambiguation (d5b0 skill): agent QA'd that EVERY repeated selector carries a
  per-instance discriminator; modeled the repeated card as ONE `FlexipageCard`
  keyed on `data-component-id` (run-5's HomeCard had NO property — regression
  fixed). Verified in corpus.
- suggest generalization: used early ("suggest --exclude-known + gap") instead of
  returning nothing.
- routes: Home exact, Accounts `/lightning/o/*/list`; NO /lightning/** catch-all.
Corpus: 2 views · 45 comps · 3 reqs · 1 msg · 41 props; validate ✓; both views 0
orphaned. Comparable to run-5 counts but higher QUALITY (discriminators, gap-driven,
honest-coverage-gated).

NEW / persistent frictions surfaced (priority order):
1. a11e.1 EMPTY annotated tree — agent's #1 friction (reconfirmed; fix branch lost).
2. gap gives a FALSE green ("✓ no orphaned") where a broad global container
   (AppShell) scopes real controls, while `snapshot --coverage` correctly warns.
   → extend the a11e.9 chrome-only/soft-orphan signal INTO gap. (candidate follow-up)
3. Coverage gates STRUCTURE, not property CORRECTNESS: "0 orphaned ✓" fired while
   UtilityBarItem/NavItemMenu label extracts were wrong (tripled text / empty).
   Want a "property extracts resolve empty/duplicate" check. (candidate new yak)
4. Known: stats omits messages (a11e.5), search ignores requests/messages,
   network get rejects --tab (a11e.6), capture novelty + --out phantom views
   (a11e.7/.10), eval light-DOM vs matcher shadow-DOM divergence (skill note).
iframe internals (1f4a) still unmodeled — as deferred.

---
▸ 2026-08-18 render fix (a11e.1) RECOVERED + cherry-picked onto the branch

(69bd723) — the lost commit was alive on integration/full-stack (1e47e30), never
merged to main. Tree renders live. Branch now carries FIVE fixes:
509a38e gap-candidates · 3b2b96b skill-discriminator · bc8e2f9 coverage-advisory
· 6c61854 suggest-candidates · 69bd723 render-empty-tree.
Next candidate before another measurement run: extend the a11e.9 chrome-only
signal into `gap` (gap gave a false "✓ no orphaned" where --coverage warned).
Then a run to test whether the now-visible property tree lets the agent
self-catch property-extraction bugs (run-6's UtilityBarItem/NavItemMenu label
bugs) in one pass.

---
▸ 2026-08-18 gap chrome-only advisory landed (980f8ec) — 6th fix on the branch.

Batch now: 509a38e gap-candidates · 3b2b96b skill-discriminator · bc8e2f9
coverage-advisory · 6c61854 suggest-candidates · 69bd723 render-empty-tree ·
980f8ec gap-chrome-only. Full go test + jest (60) green. Kicking off measurement
run-7 (all 6 fixes; bare cold start; unbiased prompt) — watching especially
whether the now-VISIBLE property tree lets the agent self-catch property-extract
bugs (run-6's tripled/empty labels) in one pass.

---
▸ 2026-08-18 MEASUREMENT run-7 (all 6 fixes, bare cold start, unbiased prompt).

Corpus: 2 views · 41 comps · 3 reqs · 1 msg; validate ✓; both 0-orphaned; no
catch-all route; cards keyed by data-component-id (addressable).
Fix payoffs observed:
- render (a11e.1): the now-VISIBLE annotated tree let the agent SELF-CATCH a
  property bug in-authoring — "broadened GlobalHeaderAction label 'button'→'a,button'
  after the annotated tree showed 2/7 items label-less." Exactly the property-QA-in-
  the-tree win we wanted (run-6 needed N wait-for probes for this class of bug).
- gap/coverage honesty (a11e.9 + gap ext): on Accounts, "0 orphaned ✓ — but with
  a warning: no view modeled this page…"; agent called it "the single best 'the
  coverage model protected me' moment" and it drove a real ObjectListView instead
  of a fake green.
- gap/suggest generalization (a11e.2): "suggest --exclude-known + gap were the
  high-value discovery tools… surfaced stable hooks immediately."
TOP REMAINING FRICTION (repeated run-6 AND run-7): no command to DUMP/INSPECT a
specific node's facts (tag/classes/attrs/ancestors) — on shadow-DOM pages
`browser eval` querySelector returns [] and the agent AGAIN hand-wrote Python over
*.snap.tree.json. Two asks:
  (a) `sightmap inspect <node-id|selector>` — dump a captured node's facts (the
      standalone half of a11e.2 I didn't build; I did the gap candidate-gen half).
  (b) `sightmap explain <selector|node>` — tier + owning component + conflicts
      ("the highest-leverage missing command," per the agent).
Other known: network get --tab (a11e.6), rsp-body nondeterminism (66f6),
multi-coverage ingests loose *.snap.tree.json (a11e.7), stats omits messages
(a11e.5), eval-vs-matcher shadow divergence (skill note). iframe (1f4a) still
deferred; run-7 named the dashboard CELL but not its internals.

---
▸ 2026-08-18 7th fix: `explain` node-inspect command + skill docs (the iteration

after run-7). Branch now: 509a38e gap-candidates · 3b2b96b skill-discriminator ·
bc8e2f9 coverage-advisory · 6c61854 suggest-candidates · 69bd723 render-empty-tree
· 980f8ec gap-chrome-only · <explain>. Kicking off run-8 to validate explain in
the loop (does it replace the Python tree-walk on the shadow-DOM Accounts page?).

---
▸ 2026-08-18 run-8 (7 fixes incl. explain). Corpus: 2 views · 40 comps · 4 reqs ·

4 msgs · 30 props; validate ✓ lint ✓; no catch-all; HomeCard has title.
explain VALIDATED: "my highest-leverage discovery tool"; NO Python tree-walk
(killed the run-6/7 fallback), incl. on the shadow-DOM Accounts page. Honest
coverage again "the reason I didn't stop at a false done." Visible tree (render
fix) again let the agent self-catch property bugs (FlowFormField label-less;
UtilityBarItem tripled). All 7 fixes healthy across runs 7 & 8.
Persistent known frictions (still open): stats omits messages (a11e.5), network/
console get reject --tab (a11e.6), multi-coverage scratch-snap phantom (a11e.7),
capture novelty on empty dir (a11e.10). NEW high-value wish: aggregated runtime
summary (dedup /aura by name+property) → yak 4f7d.
NEXT: metrics framework (Joel's ask) — see below / report.

---
▸ 2026-08-18 SCORING MECHANISM — DEFERRED (Joel wants more think time). Park the

metrics framework here for later. Recap of the proposal to return to:
- Two axes: Quality (offline-computable: view-scoped coverage %, property-health %,
  addressability %, hygiene gates) + Cost (tool-calls/tokens/dead-ends per run).
- Goodhart guard: a small hand-labeled GROUND-TRUTH set (recall × property-
  correctness) as the un-gameable anchor; auto-proxies for fast iteration.
- Build `sightmap score` (or extend report) emitting the quality vector; the
  property-health component doubles as the "correctness gate" the agent keeps
  wishing for (runs 6/7/8).
- Use a CONTROLLED Potemkin app as the reproducible benchmark (SFDC = messy
  real-world foil; empty-list/overlay variance makes it noisy as a metric).
Decision pending from Joel before we build any of this.

---
▸ 2026-08-18 FORMALIZED into PRs + issues (experiment/authoring-efficacy → main):

PRs: #244 render empty-tree · #245 authoring efficacy (gap+suggest candidate gen,
explain, chrome-only coverage+gap, discriminator skill rule; minor) · #246 stats
messages. Issues (deferred): #247 devtools flag/index unify · #248 multi-coverage
[View]-keyed · #249 over-general route signal · #250 stats per-view globals ·
#251 capture first-baseline repro · #252 iframe descent · #253 aggregated runtime
summary. STILL PARKED here (not filed, minor/deferred): scoring mechanism (top of
this yak), d5b0 thread-2 (flag indistinguishable siblings), a11e.2 tuning
(frequency-aware ranking, suggest icon-noise). 5e77 shorn (#223). a11e fully
projected. Experiment branch fully represented by #244+#245.
