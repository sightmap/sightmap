---
id: sightmap-73d1
title: 'browser: read the clipboard in run scripts'
status: shaving
type: task
priority: 3
created: '2026-12-03T23:56:57Z'
parent: sightmap-cd4b
tags:
- agent-pilot
source: https://github.com/sightmap/sightmap/issues/598
prs:
- https://github.com/sightmap/sightmap/pull/607
---

Want `expect --clipboard TEXT` (grant clipboard-read in the session). ~6 checks (Copy link, Copy ID) stub navigator.clipboard through eval.

#### 2026-12-07T21:38:21Z

*delta:sightmap*

Implemented on branch browser-verification-verbs (local only): expect --clipboard TEXT, get clipboard, via Browser.grantPermissions + readText. See BRANCH-NOTES.md.

#### 2026-12-07T21:46:57Z

*delta:sightmap*

Final commit on branch browser-verification-verbs (local remote only, no PR): 7922083c. Changeset browser-expect-clipboard.md.

#### 2026-12-07T22:06:15Z

*delta:App-Builder Bake-Off · kind: move · from: hairy · to: shaving · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAFwLw5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-12-11T00:06:01Z

*signals-design*

PR #607 opened (browser-verbs/clipboard), in GitHub stack #613 on origin/main 6be51408. Needs Joel's approving review; not merged.

#### 2026-12-14T22:49:23Z

*herd-cd4b-review*

Claim (herd-cd4b-review): worker stack-fb-1 addresses Clint's and Indent's review feedback on PR #607 as a follow-up commit on its branch, restacked with gh stack. Scope and decisions are in the sightmap-cd4b batch note. Evidence: gofmt, go test ./..., skills drift check, plus the new CI-run unit tests named in the brief. The herd shears after merge.
