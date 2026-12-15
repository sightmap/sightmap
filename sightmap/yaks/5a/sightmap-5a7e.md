---
id: sightmap-5a7e
title: 'browser: read web storage in run scripts and expect'
status: shorn
type: task
priority: 3
created: '2026-12-03T23:56:55Z'
parent: sightmap-cd4b
tags:
- agent-pilot
source: https://github.com/sightmap/sightmap/issues/602
prs:
- https://github.com/sightmap/sightmap/pull/611
---

Want `storage get KEY [--session]` and `expect --storage KEY=VALUE` / `--storage-absent KEY` (JSON-aware: `--storage KEY.path=V`). ~22 checks read localStorage/sessionStorage through eval today (drafts, persisted display options, favourites, last team).

#### 2026-12-07T21:32:59Z

*delta:sightmap*

Implemented on branch browser-verification-verbs (local only): browser storage get, expect --storage/--storage-absent/--session, JSON paths via sightmap.JSONPath, run step. See BRANCH-NOTES.md.

#### 2026-12-07T21:46:55Z

*delta:sightmap*

Final commit on branch browser-verification-verbs (local remote only, no PR): a74cef05. Changeset browser-storage.md.

#### 2026-12-07T22:06:08Z

*delta:App-Builder Bake-Off · kind: move · from: hairy · to: shaving · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAFwLw5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-12-11T00:06:04Z

*signals-design*

PR #611 opened (browser-verbs/storage), in GitHub stack #613 on origin/main 6be51408. Needs Joel's approving review; not merged.

#### 2026-12-14T22:49:27Z

*herd-cd4b-review*

Claim (herd-cd4b-review): worker stack-fb-1 addresses Clint's and Indent's review feedback on PR #611 as a follow-up commit on its branch, restacked with gh stack. Scope and decisions are in the sightmap-cd4b batch note. Evidence: gofmt, go test ./..., skills drift check, plus the new CI-run unit tests named in the brief. The herd shears after merge.

#### 2026-12-14T23:52:16Z

*stack-fb-1*

Milestone: #611 follow-up committed as e6774ea6 on `browser-verbs/storage` (not yet pushed).

Done: docs intro and Steps list gain `storage`; `slices.Sort`; the page-side read collects into `Object.create(null)` (real-Chrome test with a `__proto__` key fails against a plain object, verified); `draft.` is the exact key only.

Decision: the empty-segment rule is general, not just a trailing dot: any split that leaves an empty path segment (`draft.`, `a..b`) or an empty key (`.a`) is skipped in `storageRefs`, so a name is only read as the exact key or as a path with no empty parts. `a..b` still tries key `a.` with path `b` (a real key can end in a dot). Rejected: special-casing only a trailing dot, which would leave `a..b` falling back to key `a` with path `.b`.

Decision: no new `sort` import work needed beyond the swap; `storageKeys` order is unchanged, and `Keys` from the page is still sorted for stable failure messages.

#### 2026-12-15T00:15:01Z

*herd-cd4b-review*

Herd check: stack-fb-1 pushed e6774ea6 on PR #611. At the stack top (36ccfe2e) I re-ran gofmt, go vet, go test ./... and SIGHTMAP_CHROME_E2E=1 go test ./cmd/sightmap ./browser: all pass (the first combined Chrome run hung ./browser to its 600s timeout; three reruns — browser alone, cmd alone, both — passed, so recorded as a flake). Ready to merge with the stack.

#### 2026-12-15T05:13:54Z

*herd-cd4b-review*

Merged as #611 (ee622708) on main, via an atomic squash stack merge after restacking onto main.

#### 2026-12-15T05:13:55Z

*herd-cd4b-review · kind: move · from: shaving · to: shorn · thread: ksQQhHhhFO-CTzugGf4P7DJbOJLOALadIJIBxBCA0aLJyrhJPreUvVwLftHG*

moved: shaving -> shorn

#### 2026-12-15T05:13:55Z

*herd-cd4b-review · kind: change*

`browser storage get` and `expect --storage`/`--storage-absent` read web storage
