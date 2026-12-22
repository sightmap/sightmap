---
id: sightmap-ecc9
title: 'STRATEGIC: unify tests + macros on the corpus (learned, healing trajectories)'
status: dead
type: feature
priority: 3
created: '2026-07-26T15:37:02Z'
tags:
- macros
- testing
- roadmap
- spec
- sep
---

Chip's Plane eval Part 2 makes a strong case that .sightmap/tests/ (a corpus-as-page-object smoke suite) and the spec's open 'macros' roadmap item are the SAME primitive with two front-ends: 'a macro with postconditions is a test, and a test is a recorded trajectory with assertions' — build once. Demand is quantified: both mutation A/B runs burned 19-23 commands re-deriving one trajectory (locate item -> open detail -> open priority dropdown -> pick -> verify); a parameterized set_work_item_priority(key,value) macro collapses that to one call. Component queries are the right healing substrate (corpus owns identity->selector; re-curate one component to heal every macro that names it — structurally better than Playwright's per-script raw selectors). THREE prerequisites, all fixes the core product needs anyway, sequence FIRST: (1) portal/dropdown visibility (sightmap-<portal yak>) — else a macro bakes an unhealable coordinate step; the recorder should REFUSE to record coordinate-clicks rather than hide the gap; (2) per-step postconditions (step = (component-query action, expected view/component state); escalate to an agent on failure) — the step-boundary-primitives yak; (3) reliable view identity (route matching, [sightmap-5879](/sightmap/yaks/58/sightmap-5879.md) trailing-slash) — macros multiply the blast radius of silent route-match failures. Also: encode waits-not-sleeps. Likely needs a macros SEP. This is a discussion/roadmap anchor, not immediate impl. Origin: Plane eval Part 2 §4.

#### 2026-07-26T16:16:45Z

Joel: the team is convinced macros are useful; time to START A SEP to flesh this out. Scope for the SEP draft: (1) macro format = ordered steps of (component-query action, expected view/component postcondition) + component-query 'wait until matches' boundaries (not sleeps); (2) EXPLICIT unification with the test-substrate — a macro with postconditions IS a test; .sightmap/tests/ and the macro engine are one primitive, two front-ends (record/replay/heal vs assert); (3) healing model = corpus owns identity->selector, re-curate one component to heal every macro that names it; (4) a role in AUTHORING too (Joel's point) — recorded trajectories can drive capture/coverage and propose memory. Call out the hard prerequisites as SEP non-goals-for-now but sequencing deps: portal visibility ([sightmap-4d6c](/sightmap/yaks/4d/sightmap-4d6c.md)), per-step postconditions ([sightmap-3a5f](/sightmap/yaks/3a/sightmap-3a5f.md)), reliable view identity ([sightmap-5879](/sightmap/yaks/58/sightmap-5879.md)), and 'refuse to record coordinate-click steps'. Depends on the properties SEP ([sightmap-2c50](/sightmap/yaks/2c/sightmap-2c50.md)) for property-based step identity.

#### 2026-12-22T21:50:59Z

*yak-tidy-2212*

Obviated: "a macro with postconditions is a test" is what sightkick built. A signal read backwards in an environment that can cause it is a procedure, and a check is a procedure plus a judgement by recognition over its trace, all over the corpus. Nothing for the sightmap spec to take on.

#### 2026-12-22T21:51:00Z

*yak-tidy-2212 · kind: move · from: hairy · to: dead · thread: ksQQra4Mqt-1RaqlOPxk4d5HZJLOAMg8P5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> dead