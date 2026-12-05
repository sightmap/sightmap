---
id: sightmap-5e77.3
title: view-route generality — push the author to refine over-general catch-all routes
status: shorn
type: feature
priority: 3
created: '2026-08-15T17:30:00Z'
parent: sightmap-5e77
tags:
- authoring
- skill
- coverage
---

Joel's point (2026-08-15): an author "ought to be able to figure out that
`route: /lightning/**` is too general as it sees more views — not get hung up on
it being 'correct' just because it matches every page." Independent of SEP-0008
(parameterized routes, PR #166 — deliberately NOT leaned on here).

This is a general authoring-model gap: nothing today pushes the author to split a
catch-all view into specific ones as distinct pages appear. Two threads:
1. **Skill guidance**: teach that a route matching every page is a smell; as new
   distinct views appear, carve specific routes and demote the catch-all (or drop
   it). Add a concrete refine-the-route step to the per-page loop.
2. **Coverage-model / tooling** (investigate — may cross into a11e): does any
   tool signal "this view's route is suspiciously broad / N pages collapse onto
   one view"? If not, consider a coverage or `discover`/`stats` signal that
   surfaces over-general routes, so the skill has something to lean on rather
   than pure prose.

Validate empirically: navigate SFDC to a 2nd distinct Lightning view (e.g. a
record or list page) under the full-binary daemon and see whether the current
tools give the author ANY signal that `/lightning/**` is too broad. Record the
finding here; it decides how much is skill vs. tooling.

---
▸ 2026-08-15 EMPIRICAL FINDING (full binary, live SFDC). Navigated Home →

Accounts list (`/lightning/o/Account/list?filterName=__Recent`), a structurally
distinct view. Result: the tools give ZERO signal the route is too broad, and
one tool actively MISLEADS:
- `snapshot` on the list page prints `[View: LightningApp] route: /lightning/**`
  (same catch-all) with a much sparser Guide (only chrome: UtilityBar/SkipLink/
  AppLauncher/AppShell; all Home content absent) — but reports no problem.
- `discover` prints `✓ /lightning/o/Account/list  [LightningApp]` — i.e. it marks
  a completely different page as ✓ MAPPED/done purely because the catch-all
  matched. An author reading discover would believe coverage is complete.

So skill prose alone is insufficient — `discover`'s green ✓ affirmatively tells
the author the opposite of what we want. Leaning toward BOTH: (1) skill guidance
(a route matching structurally divergent pages / a view whose component coverage
swings wildly across URLs is a smell → carve specific routes), and (2) a tooling
signal — e.g. `discover`/`coverage` flagging when one view matches pages with
divergent component sets, or a "view X matched N structurally distinct URLs"
hint — so the skill has something real to lean on. Both halves tracked here
under 5e77 per Joel's call (2026-08-15: file toolset gaps found during the skill
arc under 5e77, don't gate the skill work on them; if a gap becomes a speedbump
on the SFDC test, file a small upstream issue and fix it proactively).

---
▸ 2026-08-16 SPLIT. The SKILL half ("keep routes specific" guidance) shipped in

#223 and stays here (5e77 = skills). The TOOLING half (discover/coverage should
signal an over-general route) is peeled to a11e.8 (a11e = toolset). This yak now
covers only the skill guidance.

Minor adjacent friction seen: `browser wait-for --load` times out (15s) on the
Lightning SPA (continuous XHR/websocket → never "load complete"). Low priority;
note for the browser skill (prefer `wait-for --url`/`--selector`, or a fixed
sleep, on SPAs).

---
▸ 2026-08-18T15:12:44Z

Shorn: landed in PR #223 (merged, commit 31ae338 on main). Issue #222 closed.
