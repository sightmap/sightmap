---
id: sightmap-b0c4
title: 'browser: history back/forward as run steps'
status: shaving
type: task
priority: 3
created: '2026-12-03T23:56:55Z'
parent: sightmap-cd4b
tags:
- agent-pilot
source: https://github.com/sightmap/sightmap/issues/601
prs:
- https://github.com/sightmap/sightmap/pull/610
---

Want `back` and `forward` steps (settling like navigate, and `expect --url` after). ~23 checks call history.back() through eval to test URL-replace vs push and Back behaviour.

#### 2026-12-07T21:25:20Z

*delta:sightmap*

Implemented on branch browser-verification-verbs (local only): back/forward commands and run steps via Page.navigateToHistoryEntry; settle = URL is the entry's and readyState complete. See BRANCH-NOTES.md.

#### 2026-12-07T21:46:53Z

*delta:sightmap*

Final commit on branch browser-verification-verbs (local remote only, no PR): ee80197f. Changeset browser-back-forward.md.

#### 2026-12-07T22:06:03Z

*delta:App-Builder Bake-Off · kind: move · from: hairy · to: shaving · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAFwLw5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-12-11T00:06:04Z

*signals-design*

PR #610 opened (browser-verbs/back-forward), in GitHub stack #613 on origin/main 6be51408. Needs Joel's approving review; not merged.

#### 2026-12-14T22:49:26Z

*herd-cd4b-review*

Claim (herd-cd4b-review): worker stack-fb-1 addresses Clint's and Indent's review feedback on PR #610 as a follow-up commit on its branch, restacked with gh stack. Scope and decisions are in the sightmap-cd4b batch note. Evidence: gofmt, go test ./..., skills drift check, plus the new CI-run unit tests named in the brief. The herd shears after merge.
