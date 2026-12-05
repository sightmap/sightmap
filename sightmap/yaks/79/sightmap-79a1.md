---
id: sightmap-79a1
title: 'Investigate: sel-probe (live) UNDER-reports on the jetblue home page -- returns 0 for selectors that querySelectorAll + offline both match'
status: hairy
type: bug
priority: 2
created: '2026-09-08T00:46:33Z'
tags:
- match
- selectors
- loudness
---

From a directed corpus pass on jetblue home (sites-be35). sightmap sel-probe returned live=0 for several present, VISIBLE elements -- [data-fs-element=submit], [data-fs-element=input-search] a, a.rounded-button, [data-fs-element=points-toggle], [data-fs-element=dy-container] a -- while BOTH the offline Go matcher AND a live 'browser eval' querySelectorAll matched them (1/1/1/2/3). (a.dy_cta matched 1/1, so it is selector-specific, not a blanket outage.) So on this page sel-probe -- which authors are told to trust as live ground truth ('sel-probe before writing YAML') -- UNDER-reports, the OPPOSITE direction from d85b (offline blindness on :has/:not).

Why it matters: it corrupts both the authoring discipline and the directed-pass ground truth. Critically, the divergences run BOTH ways across pages -- checkout: live sel-probe=18 / offline=0 (via :has, d85b); home: sel-probe=0 / offline=N -- so NEITHER sel-probe nor the offline matcher is a universally reliable oracle. In this pass 'browser eval' querySelectorAll was the only consistent ground truth.

Root cause unknown: timing/hydration (the home marketing app is Next.js), shadow DOM, an iframe boundary, or a sel-probe scoping bug. Investigate + fix, or at minimum make sel-probe warn when it disagrees with querySelectorAll. Related: [sightmap-0052](/sightmap/yaks/00/sightmap-0052.md) (shorn; offline attribute-capture gaps), [sightmap-d85b](/sightmap/yaks/d8/sightmap-d85b.md) (offline :has/:not). Methodology note for the remaining directed passes: corroborate every count with 'browser eval' querySelectorAll, don't trust sel-probe alone.

#### 2026-09-08T16:02:46Z

*Joel Webber*

ROOT-CAUSED + FIXED + live-verified. Cause: browser/deepquery.js __smDeepQueryAll walked via node.children; JB booker <form> has a control named 'children' (passenger count), so HTMLFormElement's named getter ([LegacyOverrideBuiltIns]) returns that <input> for form.children instead of the HTMLCollection -> 'children is not iterable' throws on that form -> the blanket catch returns a TRUNCATED result (walk aborted at node 505/1050), so every match AFTER the form in doc order silently read 0. Not timing/shadow/iframe. Fix: traverse via cached Node.prototype childNodes + Element.prototype matches/shadowRoot getters (bypass named-property shadowing); accessors cached INSIDE the fn (top-level const would re-declare on the 2nd of sel-probe's 3 evals -> 'already declared'; file must stay function-declarations-only per deepquery.go). Also fixes click/fill (shared via actionsJS). Live re-verify on jetblue.com home: sel-probe now == native querySelectorAll for all flagged selectors (submit 1/1, input-search a 1/1, rounded-button 1/1, points-toggle 2/2, dy-container a 3/3, dy_cta 1/1). jest 10/10 (added named-property-collision regression), go build+test green, gofmt clean, changeset added (patch). REMAINING: land as PR.

#### 2026-09-08T16:16:26Z

*Joel Webber*

Wrapped into a single tracking issue + PR (both parity fixes, per JW): sightmap#410 (issue, full extent) closed by sightmap#411 (PR, 2 commits: fix(match) offline :not(:has())+combinator-:not; fix(browser) deepquery form named-property collision). CI build+test running; local CI-equiv green (gofmt/skills-drift/build/test). Awaiting #411 merge to shear.