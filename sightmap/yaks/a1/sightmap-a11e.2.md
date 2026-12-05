---
id: sightmap-a11e.2
title: gap/suggest yield no selector hints on attribute-less DOM (hashed ids + framework
status: shorn
type: feature
priority: 3
created: '2026-08-15T17:00:00Z'
parent: sightmap-a11e
tags:
- authoring
- toolset
- discovery
---

On Lightning, discovery gave the author ZERO actionable output:
- `sightmap gap` returned `inside: (no stable ancestor)` for all 57 orphans.
- `sightmap suggest` returned "No candidate selectors found."

Step 1c of `sightmap-authoring` (Unlabeled clusters → `→` selector hint →
`sel-probe`) depends on those hints. On a DOM with no `data-testid`/
`data-component` and only hashed ids, both tools give up, and the author had to
reverse-engineer container wrappers by parsing the 528 KB tree JSON by hand — a
technique the skill never documents.

## Two threads (either or both)
1. **Tool capability**: can `gap`/`suggest` rank *stable framework classes*
   (`slds-*`, `force*`, `one*`, custom-element tag names like `one-appnav`) as
   candidate selectors instead of returning nothing? Even a low-confidence hint
   beats silence. This is the higher-value fix — it makes the toolset useful on
   the whole class of framework-generated (Salesforce/Aura/LWC, Angular, etc.)
   DOMs, not just sites with test attributes.
2. **Skill fallback**: failing (1), the authoring skill needs a documented
   fallback path for attribute-poor DOMs (how to find container wrappers from
   coverage clusters without `→` hints). This half overlaps the spec-additions
   skill update.

MEDIUM. (1) is the substantive tool change; (2) is cheap doc.

---
▸ 2026-08-15 RECONFIRMED on the SFDC re-test: `gap` returned 11 orphans all as

`inside: (no stable ancestor) → (no selector hint)`, `suggest` empty. The agent
abandoned both and hand-wrote a Python reader over the `--tree-out` JSON to mine
`classes`/`attrs`/`data-component-id` — where all the real selector intelligence
lived. That points at a concrete, high-value fix for (1): a built-in per-node
**attrs / selector-candidate dump** (rank `data-*`/`id`/stable framework classes),
essentially what the agent hand-rolled. It would also help even off shadow DOM.
The `--tree-out` JSON being a single ~500 KB line makes DIY mining painful, so
the built-in dump is the right home for it.

---
▸ 2026-08-18 IMPLEMENTED (branch experiment/authoring-efficacy, coverage/hooks.go):

`gap` now generalizes candidate generation beyond data-testid/data-component.
New `coverage.SelectorCandidates(el)` ranks custom-element tags, design-system
classes (tag.cls), ids (#id or [id^=] for counters), other stable data-*,
name/href-suffix/aria-label — dropping only clearly machine-generated tokens
(aura ids, 4+ digit runs, 8+ hex runs, word-<hash> segments). data-* still ranks
highest but is ONE input, not an override (per Joel). `coverage.NearestHookAncestor`
gives a broadened container hook. gap prints a ranked `→ cand · cand · cand` line
plus a `container:` line on the hook-poor path; strict data-attr output unchanged
(ArrowHint still leads when present). Unit tests in coverage/hooks_test.go.

Verified live on SFDC Home (bare corpus): 139 orphans, EVERY cluster now emits
real candidates + container hook (was uniformly "(no stable ancestor) → (no
hint)"). e.g. nav items → one-app-nav-bar-item-root; Refresh → button.refreshButton
(container div.refreshContainer); list buttons → a.slds-button_reset scoped by
one-app-nav-bar-menu-button.

TUNING FOLLOW-UPS (not done, don't over-fit to SFDC):
- Ranking: a ubiquitous base class (button.slds-button) can outrank a specific
  one (button.refreshButton). Right fix is frequency-aware ranking (gap has the
  whole tree; prefer the rarer class). Needs a class→count map plumbed into
  ranking.
- suggest/scan.js has the SAME data-testid-override bug (line ~36 `continue`
  discards every non-data-attr candidate it scanned). Left for a follow-up;
  with gap strong, also revisit whether `suggest` still pays its freight (Joel
  mused about retiring it).

---
▸ 2026-08-18 suggest/scan.js FIXED too (commit 6c61854): the data-testid-override

bug (bare `continue` past every non-data-attr element) is gone. New JS __smBestHook
mirrors the Go coverage.SelectorCandidates priority; __smCandidateWorthy limits
the '*' deep-walk to controls/landmarks/custom-elements/data-attr nodes so layout
wrappers don't flood output. Live-verified on SFDC Home: was "No candidate
selectors found" → now 20+ real candidates (one-app-nav-bar-item-root,
a.slds-context-bar__label-action, flowruntime-screen-field, force-empty-state…).
Jest: 11/11. Minor remaining noise: icon-primitive custom elements
(lightning-primitive-icon ×50) rank high; a future icon/size filter could help,
but not over-fitting now. gap + suggest now both do generalized candidate gen.

---
▸ 2026-08-18 run-7: the gap/suggest candidate-gen half is landed & working, but

the STANDALONE node-facts dump is still missing and still forces Python on
shadow-DOM pages. Split out the remaining lever: a `sightmap inspect <node-id|
selector>` that dumps a captured node's tag/classes/attrs/ancestors from the tree
(shadow-transparent, like the offline matcher). Sibling idea from the agent: a
`sightmap explain <selector|node>` returning tier + owning component + conflicts.
Candidates for the NEXT iteration batch (not yet built).

---
▸ 2026-08-18 node-inspect lever BUILT: new `sightmap explain` command (commit in

experiment/authoring-efficacy) — node-first (selector | --id | --grep), live or
offline via --snap, dumps facts + ranked SelectorCandidates + tier/owner +
ancestor hooks; shadow-transparent. Documented in the authoring skill (tool table
+ Step 1c). Live+offline verified on SFDC (grep 'Refresh' → button.refreshButton
candidate, T2 ← ReportChartCard; --snap grep 'App Launcher' → T1 ← AppLauncher +
ancestor owners). This is the standalone half a11e.2 was missing; with gap+suggest
candidate-gen already done, a11e.2's core deliverables are complete. Remaining are
minor TUNING follow-ups only (frequency-aware ranking to prefer rare over generic
base classes; suggest icon-primitive noise filter) — not blocking.

---
▸ 2026-08-18 run-8 VALIDATED explain in the loop: the agent called `explain` "my

highest-leverage discovery tool" and — unlike run-6/run-7 — did NOT hand-write
Python over the tree JSON at any point, including on the shadow-DOM Accounts page.
The gap/suggest generalization + explain together close the discovery arc. Shearing:
core deliverables done; residual tuning (frequency-aware class ranking; suggest
icon noise) tracked in e7c2's candidate list.
