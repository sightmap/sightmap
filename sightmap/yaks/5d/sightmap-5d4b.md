---
id: sightmap-5d4b
title: 'expect/get: computed style reads (color, font-weight, opacity, font-style) by query'
status: shorn
type: feature
priority: 2
created: '2026-11-24T02:15:02Z'
parent: sightmap-cd4b
tags:
- browser
- agent-pilot
source: https://github.com/sightmap/sightmap/issues/597
prs:
- https://github.com/sightmap/sightmap/pull/606
---

#### 2026-11-24T02:15:25Z

*agent*

46 eval lines in 32 of ~ 390 checks read getComputedStyle: muted vs normal text colour, red destructive item, semibold title, reduced opacity while saving, italic, accent chip. Want: a style property source in the corpus (from: dom.style, path: color) and/or expect --style color~=..., with colour comparisons that tolerate format (rgb vs hex) and a 'muted relative to' helper perhaps later. Rank: the largest tool-side eval group after attributes and text.

#### 2026-12-03T23:56:30Z

*agent*

Count now ~72 checks with computed-style eval steps.

#### 2026-12-07T21:30:29Z

*delta:sightmap*

Implemented on branch browser-verification-verbs (local only): style:CSS-PROPERTY built-in in get --props / expect --prop with colour/number/weight normalisation (no corpus-side dom.style source added; that would need an SEP). See BRANCH-NOTES.md.

#### 2026-12-07T21:46:54Z

*delta:sightmap*

Final commit on branch browser-verification-verbs (local remote only, no PR): 22afd735. Changeset browser-computed-style.md. A corpus dom.style source is not done (would need an SEP).

#### 2026-12-07T22:06:05Z

*delta:App-Builder Bake-Off · kind: move · from: hairy · to: shaving · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAFwLw5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-12-11T00:06:00Z

*signals-design*

PR #606 opened (browser-verbs/computed-style), in GitHub stack #613 on origin/main 6be51408. Needs Joel's approving review; not merged.

#### 2026-12-14T22:49:22Z

*herd-cd4b-review*

Claim (herd-cd4b-review): worker stack-fb-1 addresses Clint's and Indent's review feedback on PR #606 as a follow-up commit on its branch, restacked with gh stack. Scope and decisions are in the sightmap-cd4b batch note. Evidence: gofmt, go test ./..., skills drift check, plus the new CI-run unit tests named in the brief. The herd shears after merge.

#### 2026-12-14T23:15:14Z

*stack-fb-1*

Milestone: #606 follow-up committed as 37459207 on `browser-verbs/computed-style` (not yet pushed). The rebase onto the 605 follow-up conflicted in the `get` docs paragraph, the skill paragraph and `Styles`/`DeclaresValue` in `componentState`; resolved by keeping both sides (605 wording plus the `style:` clauses).

Done: alpha at 8-bit precision, case folded only for colours/units/keyword-only values, `styleNamesIn` splits on `|`, one eval per child frame (real-Chrome test over top, same-origin, cross-origin and nested frames), Jest tests for `__smComputedStyles`, help and flag-table text, raw-text clause for list conditions, doc-comment suggestions.

Decision: alpha compares at 8-bit precision (`round(a*255)`), normalised as `qa/255` to 3 decimals, rather than an explicit tolerance. Rejected: comparing floats with an epsilon of 1/510, which needs a second comparison path beside the string normal form. Quantising gives the same half-of-1/255 tolerance and keeps one canonical string, so `rgba(255, 0, 0, 0.996)` equals `#ff0000fe` and neither equals `red`.

Decision: case folding is by syntax, not by property list. Colours are folded (named colours and hex are case-insensitive wherever they appear, so a custom property holding `Red` still equals `red`), numbers and units are folded, and a value made only of bare keywords (`Italic`, `Underline Solid`) is folded unless the property is a custom property. Everything else (custom-property tokens like `Ready`, `url("/Img/A.png")`, quoted font names) keeps its case. Rejected: a per-property allowlist of keyword properties, which would silently stop folding any property it forgot.

#### 2026-12-15T00:14:57Z

*herd-cd4b-review*

Herd check: stack-fb-1 pushed 37459207 on PR #606. At the stack top (36ccfe2e) I re-ran gofmt, go vet, go test ./... and SIGHTMAP_CHROME_E2E=1 go test ./cmd/sightmap ./browser: all pass (the first combined Chrome run hung ./browser to its 600s timeout; three reruns — browser alone, cmd alone, both — passed, so recorded as a flake). Ready to merge with the stack.

#### 2026-12-15T05:13:47Z

*herd-cd4b-review*

Merged as #606 (e5a8c40e) on main, via an atomic squash stack merge after restacking onto main.

#### 2026-12-15T05:13:48Z

*herd-cd4b-review · kind: move · from: shaving · to: shorn · thread: ksQQhHhhFO-CTzugGf4P7DJbOJLOALadIJIBxBCA0aLJyrhJPreUvVwLftHG*

moved: shaving -> shorn

#### 2026-12-15T05:13:48Z

*herd-cd4b-review · kind: change*

`browser get`/`expect` read computed style (`style:PROP`), comparing colours, numbers and font weights by meaning
