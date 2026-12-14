---
id: sightmap-5d4b
title: 'expect/get: computed style reads (color, font-weight, opacity, font-style) by query'
status: shaving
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
