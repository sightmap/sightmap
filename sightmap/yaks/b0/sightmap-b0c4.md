---
id: sightmap-b0c4
title: 'browser: history back/forward as run steps'
status: shorn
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

#### 2026-12-14T23:50:11Z

*stack-fb-1*

Milestone: #610 follow-up committed as 0f828e9f on `browser-verbs/back-forward` (not yet pushed).

Done: `HistoryGo` arrival is the requested entry being current (`Page.getNavigationHistory` currentIndex) plus `readyState` complete; a redirect on arrival succeeds and reports the actual URL; a timeout reports `waited for <want>, the page was at <at>`; the `map[bool]string` is an `if`; docs intro/Steps/--settle lists, both skill copies, changeset. Fake-CDP tests (same URL, redirect, timeout, no entry; the same-URL test fails against the old URL-only check, which I verified by temporarily restoring it) plus real-Chrome cases for same-URL entries, a redirect on arrival, and a bfcache back.

Decision: arrival compares `currentIndex` with the requested index, not the entry id. A redirect on arrival replaces the entry in place and keeps its index, and the id of a replaced entry is not stable. Rejected: matching the entry id as well, which would hang on exactly the redirect case Indent described.

Decision: the bfcache check is a real-Chrome test of `expect --request --since navigate` after `back` (the window must exclude the page left behind). It was verified to fail when the boundary moves on Document requests only, and it skips with a message if a Chrome build does not bfcache the page. Rejected: asserting on the collector directly, which would not show the user-visible behaviour Clint asked about.

#### 2026-12-15T00:15:00Z

*herd-cd4b-review*

Herd check: stack-fb-1 pushed 0f828e9f on PR #610. At the stack top (36ccfe2e) I re-ran gofmt, go vet, go test ./... and SIGHTMAP_CHROME_E2E=1 go test ./cmd/sightmap ./browser: all pass (the first combined Chrome run hung ./browser to its 600s timeout; three reruns — browser alone, cmd alone, both — passed, so recorded as a flake). Ready to merge with the stack.

#### 2026-12-15T05:13:53Z

*herd-cd4b-review*

Merged as #610 (6f444ffa) on main, via an atomic squash stack merge after restacking onto main.

#### 2026-12-15T05:13:53Z

*herd-cd4b-review · kind: move · from: shaving · to: shorn · thread: ksQQhHhhFO-CTzugGf4P7DJbOJLOALadIJIBxBCA0aLJyrhJPreUvVwLftHG*

moved: shaving -> shorn

#### 2026-12-15T05:13:53Z

*herd-cd4b-review · kind: change*

`browser back` and `forward` step through session history, as commands and `run` steps
