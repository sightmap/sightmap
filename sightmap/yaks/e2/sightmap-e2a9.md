---
id: sightmap-e2a9
title: 'browser: assert requests in run scripts (method, path, body, count)'
status: shorn
type: task
priority: 3
created: '2026-12-03T23:56:56Z'
parent: sightmap-cd4b
tags:
- agent-pilot
source: https://github.com/sightmap/sightmap/issues/600
prs:
- https://github.com/sightmap/sightmap/pull/609
---

Want `expect --request 'PATCH /api/issues/…' [--body-has k=v] [--count N] [--since-step]` and a `network` read with --method/--path filters. ~55 checks read the network log through eval (one write per edit, no request on an unchanged value, request order). Related: f903 (buffers not reset per navigation), 66f6.

#### 2026-12-07T21:22:15Z

*delta:sightmap*

Implemented on branch browser-verification-verbs (local only), commit follows f0f37bc2: expect --request/--body-has/--count/--since, network list --method/--path/--since navigate. Collector tracks the per-tab page-load boundary (does not clear buffers, so f903's reset is still open; --since navigate gives the same read). See BRANCH-NOTES.md.

#### 2026-12-07T21:46:51Z

*delta:sightmap*

Final commit on branch browser-verification-verbs (local remote only, no PR): ebbf994c. Changeset browser-expect-request.md. f903 (reset per navigation) NOT fixed; --since navigate gives the read.

#### 2026-12-07T22:06:01Z

*delta:App-Builder Bake-Off · kind: move · from: hairy · to: shaving · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAFwLw5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-12-11T00:06:03Z

*signals-design*

PR #609 opened (browser-verbs/expect-request), in GitHub stack #613 on origin/main 6be51408. Needs Joel's approving review; not merged.

#### 2026-12-14T22:49:25Z

*herd-cd4b-review*

Claim (herd-cd4b-review): worker stack-fb-1 addresses Clint's and Indent's review feedback on PR #609 as a follow-up commit on its branch, restacked with gh stack. Scope and decisions are in the sightmap-cd4b batch note. Evidence: gofmt, go test ./..., skills drift check, plus the new CI-run unit tests named in the brief. The herd shears after merge.

#### 2026-12-14T23:45:25Z

*stack-fb-1*

Milestone: #609 follow-up committed as cd85c012 on `browser-verbs/expect-request` (not yet pushed). Real-Chrome `TestExpectRequest*` pass, including new static-image, null-key and download cases.

Done: Clint's wording (changeset, docs examples, `--request` help, both skill copies), `static=1` on request reads with `fetch` returning both rings' drops, `--body-has KEY` for a JSON null (new `sightmap.JSONPathPresent`), page-load boundary moves only on `Page.frameNavigated` for the main frame (collector enables Page and subscribes; Document requests are candidates keyed by loader), `navIndex`/candidates/eviction marks dropped in `forgetTab` when `syncTabs` drops a tab, `sightmap.JSONPath` is now the walker itself (no wrapper; callers in 610/611 use it unchanged), per-tab eviction tracking with the inconclusive rule.

Decision: the boundary is claimed through the loader id (`loaderId` on `requestWillBeSent` and on the frame in `frameNavigated`), not by matching URLs or taking "the last Document request". Rejected: last-Document-request-wins, because an aborted navigation after a committed one would then still move the boundary. A commit with no request of its own (bfcache restore) starts the window at the next request, so the page left behind is outside it.

Decision: eviction tracking is a bounded per-tab log (`evictionLog`, 10000 marks) of index, time and ring for every entry dropped from a ring front, and `Network` counts the marks inside the query's window (`NetworkDrops.InWindow`, sent as `droppedInWindow`). Rejected: comparing only the global `dropped` counter, which would make every long session inconclusive even when the drops were in another tab or before the page load.

Decision: `>=N` stays conclusive over a truncated window because retained entries already prove it; `=N`, `<=N` and `0` become inconclusive only when they would otherwise pass (a failing exact count stays an ordinary failure). The message says how many the buffer dropped from the window.

Decision: `Dropped` shown in the failure list is now the main and static rings together, since the read always includes static.

#### 2026-12-15T00:14:59Z

*herd-cd4b-review*

Herd check: stack-fb-1 pushed cd85c012 on PR #609. At the stack top (36ccfe2e) I re-ran gofmt, go vet, go test ./... and SIGHTMAP_CHROME_E2E=1 go test ./cmd/sightmap ./browser: all pass (the first combined Chrome run hung ./browser to its 600s timeout; three reruns — browser alone, cmd alone, both — passed, so recorded as a flake). Ready to merge with the stack.

#### 2026-12-15T05:13:51Z

*herd-cd4b-review*

Merged as #609 (e77be151) on main, via an atomic squash stack merge after restacking onto main.

#### 2026-12-15T05:13:52Z

*herd-cd4b-review · kind: move · from: shaving · to: shorn · thread: ksQQhHhhFO-CTzugGf4P7DJbOJLOALadIJIBxBCA0aLJyrhJPreUvVwLftHG*

moved: shaving -> shorn

#### 2026-12-15T05:13:52Z

*herd-cd4b-review · kind: change*

`browser expect --request` asserts what the page sent; `network list` filters by method, path and page load
