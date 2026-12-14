---
id: sightmap-e2a9
title: 'browser: assert requests in run scripts (method, path, body, count)'
status: shaving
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
