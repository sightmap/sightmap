---
id: sightmap-efda
title: 'browser: intercept corpus-named requests (fail, delay, stub)'
status: shaving
type: feature
priority: 3
created: '2026-12-13T17:34:10Z'
parent: sightmap-cd4b
source: https://github.com/sightmap/sightmap/issues/619
prs:
- https://github.com/sightmap/sightmap/pull/620
---

Let a test driver cause network faults and latency for corpus-named requests, with no hook inside the app: `sightmap browser intercept add|list|clear`.

Final CLI shape:

```
sightmap browser intercept add <REQUEST> [--status N] [--body JSON | --body-file F] [--content-type T] [--delay MS] [--times N] [--abort]
sightmap browser intercept add --url GLOB [--method M] [...]
sightmap browser intercept list [--json]
sightmap browser intercept clear [ID]
```

- REQUEST is a `requests:` name; it resolves to method and route through `RequestDef` matching (extracted as `RequestDef.Matches`, shared with `RequestsForURL`).
- Rules live in the daemon's collector, applied with CDP Fetch in every tab: they survive navigation and new tabs, and last until the session ends, `clear`, or `--times` runs out.
- Intercepted requests stay in the network log with the status the page saw and `intercepted: true`.
- All three verbs are also `browser run` steps. `add` prints only the rule id on stdout.

Issue and PR carry the design and the proof (unit tests plus real-Chrome tests under SIGHTMAP_CHROME_E2E=1).

#### 2026-12-14T20:41:49Z

*signals-design · kind: move · from: hairy · to: shaving · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAJm69pIBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-12-14T20:41:49Z

*signals-design*

PR https://github.com/sightmap/sightmap/pull/620 is open and waiting on Joel's review (2026-12-14). Until it merges, local/integration in Joel's sightmap checkout combines it with the other open PRs; ~/.local/bin/sightmap-int is built from that branch. Shear when the PR merges.

#### 2026-12-14T22:49:33Z

*herd-cd4b-review*

Claim (herd-cd4b-review): worker intercept-fb-1 addresses Clint's and Indent's review feedback on PR #620 as a follow-up commit pushed to its branch. Scope and decisions are in the sightmap-cd4b batch note. Evidence: gofmt, go test ./..., plus the new CI-run tests named in the brief. The herd shears after merge.
