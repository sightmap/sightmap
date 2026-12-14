---
id: sightmap-8d9a
title: 'browser: --settle waits across a navigation the action caused'
status: shaving
type: task
priority: 3
created: '2026-12-11T00:02:34Z'
parent: sightmap-cd4b
source: https://github.com/sightmap/sightmap/issues/604
prs:
- https://github.com/sightmap/sightmap/pull/614
---

#### 2026-12-11T00:06:06Z

*signals-design*

PR #614 opened (browser-verbs/settle-across-navigation), independent of the stack, based on main. Needs Joel's approving review; not merged.

#### 2026-12-14T20:41:53Z

*signals-design · kind: move · from: hairy · to: shaving · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAJm69pIBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-12-14T20:41:54Z

*signals-design*

PR https://github.com/sightmap/sightmap/pull/614 is open and waiting on Joel's review (2026-12-14). Until it merges, local/integration in Joel's sightmap checkout combines it with the other open PRs; ~/.local/bin/sightmap-int is built from that branch. Shear when the PR merges.

#### 2026-12-14T22:49:30Z

*herd-cd4b-review*

Claim (herd-cd4b-review): worker settle-fb-1 addresses Clint's and Indent's review feedback on PR #614 as a follow-up commit pushed to its branch. Scope and decisions are in the sightmap-cd4b batch note. Evidence: gofmt, go test ./..., plus the new CI-run tests named in the brief. The herd shears after merge.
