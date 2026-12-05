---
id: sightmap-d85b
title: 'Offline matcher: support relational pseudo-classes :has() and complex :not() (parity with live) -- enables single-part structural selectors'
status: hairy
type: bug
priority: 2
created: '2026-09-07T19:42:03Z'
tags:
- match
- selectors
- loudness
---

From JB dogfooding (sites-be35 herd). The offline Go tree matcher (used by snapshot/coverage/validate/capture) does not support the CSS relational pseudo-classes the live DOM matcher (sel-probe) does, so a corpus that leans on them silently diverges.

Two concrete gaps (evidence: sites/jetblue checkout.yaml):
1. :has() UNSUPPORTED offline. FormField selector 'jb-form-field-container:not(:has(jb-form-field-container))' matches 18 live / 0 offline. So snapshot/coverage/validate are BLIND to the corpus's central component; the 18 form fields pass coverage only by containment under an ancestor (ExpansionPanelContent), making the 0-orphaned green flattering.
2. Complex/descendant :not() FAILS TO PARSE offline. CheckoutNextButton 'jb-checkout button.jb-button-primary:not(jb-sign-in button)' (descendant combinator inside :not) throws a parse error in 'sightmap validate' -- the corpus does not validate clean even though the selector is valid CSS and resolves live.

Fix: bring the offline node model / selector engine to parity for :has() (descendant-relative, and :has(> ..)) and complex :not() arguments (descendant combinators, :has inside). At minimum -- echoing shorn [sightmap-0052](/sightmap/yaks/00/sightmap-0052.md)'s fallback -- sel-probe/validate must LOUDLY warn when a selector cannot be represented offline, instead of silently returning 0.

WHY THIS MATTERS NOW (design): JW is steering toward 'a component matches with a SINGLE selector part (optionally in a parent context)', using CSS relational pseudo-classes (:has/:not) for structural discrimination, INSTEAD of a bespoke sightmap structural-identification DSL (when:/children-as-identity). That is simpler to explain and leans on standard CSS -- but it only works if the offline matcher honors those pseudo-classes. This yak is the ENABLER for normalizing on the X:not(:has(Y)) leaf-scoping pattern. Related prior parity work: [sightmap-0052](/sightmap/yaks/00/sightmap-0052.md) (shorn; id/placeholder/svg gaps). Feeds sites-a045 / sites-be35.

#### 2026-09-08T00:30:09Z

*Joel Webber*

E (JW): the sightmap browser OVERLAY annotation is user-observed to miss FormField name/DOB fields -- consistent with the overlay rendering from the OFFLINE tree (this yak) rather than live JS/DOM queries, so it inherits the :has/:not blindness and d85b fixes it. Corpus defs verified INTACT (not a sweep regression); the fields resolve LIVE (sightkick tools filled them; sel-probe FormField=18). Confirm the overlay-tracks-offline hypothesis during the directed checkout pass.

#### 2026-09-08T03:43:54Z

*Joel Webber*

IMPLEMENTED (sightmap Go matcher). Root cause subtler than framed: :has() already worked offline. Real bugs: (1) :not(:has()) / :is(:has()) evaluated their inner arg via the FLAT Matches (ignores .Has), so X:not(:has(X)) over-excluded EVERY node (FormField 0 offline); (2) a descendant combinator inside :not() failed to PARSE (CheckoutNextButton). Fix: generalized SelectorPart.Not to a complex-selector list ([]ParsedSelector); made node matching ancestor-chain aware (new MatchesNodeChain; NFA threads root->node chain) so combinator-:not evaluates its ancestor constraint; :is/:not args now node-aware so nested :has works. Files: sightmap/{comps_component,sel_parse,sel_match,lint}.go, match/matcher.go. Tests: match/not_test.go + sel_parse_test cases + 2 conformance fixtures (013-not-has-leaf-scoping, 014-not-complex-descendant). Full suite green; gofmt/vet clean. JB 'sightmap validate' now PASSES (was a parse error on CheckoutNextButton). Changeset added (minor). Loudness bar met: sibling combinators still rejected loudly at parse. Live 18-count is browser-native (not this Go matcher) -> covered by unit+conformance. REMAINING: land as PR.

#### 2026-09-08T16:16:26Z

*Joel Webber*

Wrapped into a single tracking issue + PR (both parity fixes, per JW): sightmap#410 (issue, full extent) closed by sightmap#411 (PR, 2 commits: fix(match) offline :not(:has())+combinator-:not; fix(browser) deepquery form named-property collision). CI build+test running; local CI-equiv green (gofmt/skills-drift/build/test). Awaiting #411 merge to shear.