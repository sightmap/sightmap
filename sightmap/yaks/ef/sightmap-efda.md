---
id: sightmap-efda
title: 'browser: intercept corpus-named requests (fail, delay, stub)'
status: shorn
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

#### 2026-12-14T23:00:10Z

*intercept-fb-1*

Pushed 4af7de3f to browser-intercept (PR #620): docs-only follow-up.
- Item 1 (rulesMu): already fixed on the branch by Clint's commits. intercept.go names interceptTable.mu in the header and line 83; no `rulesMu` remains anywhere in the repo. No code change.
- Item 2: browser.mdx now links `browser intercept` after the inject example.
- Item 3: new-tab limit added to interaction.mdx (Note under the intercept intro) and skills/sightmap-browser/SKILL.md; go/skills regenerated.
Decision: put the new-tab note right after the "rules apply to requests made after add returns" sentence in both places, since that is where a reader forms the expectation it qualifies.
Verified the 2 s claim against collector.go (attach ticker, 2s) and AddIntercept (SyncTabs covers tabs open at add time).
Env friction: `yaks whoami --set` fails in the sandbox (git config write blocked), so YAKS_ACTOR is used instead; go/device tests need /tmp writable for unix sockets.

#### 2026-12-14T23:06:51Z

*herd-cd4b-review*

Herd check: intercept-fb-1 pushed 4af7de3f (docs only: inject→intercept pointer, new-tab-limit note in docs and skill). Read the diff; accurate against collector's 2s poll. OK to merge.

#### 2026-12-15T04:45:09Z

*herd-cd4b-review*

Herd: merged main into browser-intercept (0ff0e4e1). The conflict with #616 in collector.go was field-only, kept both. Found a real interaction: #616 reattaches a tab under the same target id with a fresh connection (Fetch off), but reconcileFetch keyed fetchOn by tab id, so a standing rule stopped applying to the reattached tab. Keyed fetchOn by *CDPConn; added TestInterceptReenablesFetchOnAReattachedTab (fails before, passes after). go test ./..., go vet, gofmt, skills drift, and real-Chrome Intercept|Collector (browser) and Intercept (cmd/sightmap) pass.

#### 2026-12-15T04:51:26Z

*herd-cd4b-review*

Merged as #620 (8abb473d) on main.

#### 2026-12-15T04:51:27Z

*herd-cd4b-review · kind: move · from: shaving · to: shorn · thread: ksQQhHhhFO-CTzugGf4P7DJbOJLOALadIJIBxBCA0aLJyrhJPreUvVwLftHG*

moved: shaving -> shorn

#### 2026-12-15T04:51:27Z

*herd-cd4b-review · kind: change*

`sightmap browser intercept` fails, delays or stubs corpus-named requests
