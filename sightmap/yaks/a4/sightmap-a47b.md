---
id: sightmap-a47b
title: 'browser: no way to stream component state changes (watch)'
status: shorn
type: task
priority: 3
created: '2026-12-14T02:34:08Z'
parent: sightmap-cd4b
source: https://github.com/sightmap/sightmap/issues/621
prs:
- https://github.com/sightmap/sightmap/pull/622
---

`sightmap browser get` reads one query per process (~70 ms+ each), so a recorder of a session's component state can only poll, and misses any state shorter than its poll period. There was no way to stream state changes.

Built `sightmap browser watch QUERY... [--props a,b,c] [--for DURATION] [--heartbeat DURATION] [--sightmap-dir DIR] [--addr ..] [--tab ..]`: a change-driven sampler printing JSON lines (start; a sample per query on the first read, then only for queries whose rows changed; one gap per outage, after which every query is printed again; end on SIGINT/SIGTERM/--for). A persistent in-page observer (MutationObserver over the document and open shadow roots, plus capture-phase input/change/focus/blur/click/keydown/keyup/transitionend/animationend and popstate/hashchange listeners) bumps a counter; each read takes the counter, extracts once, answers all queries from that extraction, rechecks the counter and re-reads (up to 5 times) if the page moved. Core logic is a CDP-free `watcher` type with unit tests; an opt-in e2e (`SIGHTMAP_CHROME_E2E=1 go test ./cmd/sightmap -run TestBrowserWatchChrome`) covers a button adding a row ([] -> [row]), a typed input value, and a reload.

Also: `get --props value` reads what is typed into a form control (on branches that already have `value`, this reuses theirs).

- Branch: `browser-watch` (off origin/main), commit 1cea1689 "browser: watch streams component-query changes as JSON lines". Signed off; changeset .changeset/browser-watch.md; skill and docs/cli/interaction.mdx updated.
- Not pushed to GitHub. It is in `local/integration` (merge commit 3ec7fc9f); the rebuilt binary is ~/.local/bin/sightmap-int.
- Merging into local/integration conflicted in cmd_browser_state.go (other branches changed readState: value/HasValue, styles), cmd_browser.go (usage) and interaction.mdx; resolved by building on their extractMatchedPage/valueControl and keeping their `value` field.
- Known limit: a state shorter than one read (tens of ms on a big page) can be missed.

#### 2026-12-14T02:38:22Z

*signals-design*

Update after the recorder's additions: gap and end lines now carry "last" (midpoint of the last successful read), all samples of one read share one "at", and a repeatable --props-for QUERY=a,b adds properties per query. Current shas: branch browser-watch = 9d6468c6 (single signed-off commit, replaces 1cea1689); local/integration merge = be346666 (replaces 3ec7fc9f); binary ~/.local/bin/sightmap-int rebuilt from it.

#### 2026-12-14T02:47:27Z

*signals-design*

Update: samples that follow a discontinuity (first read, first read after a gap, first read on a replaced document) carry "fresh":true and, when a read had succeeded before, "prev":<ms of that last good read>; ordinary samples carry neither. Current shas: branch browser-watch = acdf0272c62391f47beaa782efb5843ae7cc4bc2 (single signed-off commit, replaces 9d6468c6); local/integration merge = 2531d6c13c0c96be8e34ee7ddd60c12ee2db659f (replaces be346666); binary ~/.local/bin/sightmap-int rebuilt from it.

#### 2026-12-14T12:33:34Z

*signals-design*

Issue and PR opened from branch browser-watch (acdf0272, signed off, on current main); gate green; real-Chrome watch tests green on local/integration.

#### 2026-12-14T20:41:50Z

*signals-design · kind: move · from: hairy · to: shaving · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAJm69pIBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-12-14T20:41:51Z

*signals-design*

PR https://github.com/sightmap/sightmap/pull/622 is open and waiting on Joel's review (2026-12-14). Until it merges, local/integration in Joel's sightmap checkout combines it with the other open PRs; ~/.local/bin/sightmap-int is built from that branch. Shear when the PR merges.

#### 2026-12-14T22:49:35Z

*herd-cd4b-review*

Claim (herd-cd4b-review): worker watch-fb-1 addresses Clint's and Indent's review feedback on PR #622 as a follow-up commit pushed to its branch. Scope and decisions are in the sightmap-cd4b batch note. Evidence: gofmt, go test ./..., plus the new CI-run tests named in the brief. The herd shears after merge.

#### 2026-12-14T23:15:39Z

*watch-fb-1*

Pushed `a60c03e0` to `browser-watch` (PR #622 follow-up): bfcache fix by observer id, last-retry replaced read is an error, set of waiter callbacks, `slices.Contains`, privacy value test, page script moved to `go/browser/watch.js` with a Jest test.

Decision: the observer id is `Math.random().toString(36)` plus a timestamp, not a counter. A counter in the page would restart at the same value in every new document; a random id differs between documents.

Decision: `watcher.Document(id)` holds the "id differs from the last successful read" rule, and `readOnce` reports `replaced` when the id differs between its two installs. `WatchState.Fresh` is gone: "installed just now" is implied by a new id, and a bfcache restore is the case it could not see.

Decision: the last-retry replaced case is an error only when that last attempt saw a replacement. A counter that kept moving on the last attempt is still accepted, as before, because its document is the one that was read. `retryRead` takes the attempt as a function so both cases are unit-tested without a browser.

Decision: the Jest test for `watch.js` is kept. The script is one IIFE; `(0, eval)(source)` returns its completion value, so it loads without changes.

Decision: the real-Chrome bfcache test asserts a fresh batch with `prev` either way and logs `pageshow.persisted`, so a Chrome that does not use bfcache does not fail the test but also says it did not exercise the path. In this Chrome, bfcache engaged (`[false,true]`). Checked by disabling the id check: the test fails.

Decision: docs, the skill and the changeset now name Back/Forward (bfcache) as a replaced document; `go/skills` regenerated.

#### 2026-12-14T23:18:59Z

*herd-cd4b-review*

Herd check: watch-fb-1 pushed a60c03e0 (observer id replaces Fresh; bfcache restore is a discontinuity; last-retry replacement is a gap; waiter Set; watch.js embedded with Jest tests). Read the Go diff; re-ran go test -run Watch: ok. Worker's real-Chrome bfcache test passes and logs pageshow.persisted=[false,true]. Ready to merge.

#### 2026-12-15T04:45:10Z

*herd-cd4b-review*

Herd: merged main into browser-watch (9c23b4cc). The conflict with #605 in cmd_browser_state.go: both branches had added a form-control Value. Kept main's (readValue, privacyOf, password, DeclaresValue) and dropped the branch's duplicate field and `value` case in field(). The branch's extraction now carries main's *matchedPage. go test ./..., vet, gofmt, skills drift, jest (243), prettier, and real-Chrome cmd/sightmap Watch|Value|Browser pass.

#### 2026-12-15T04:51:27Z

*herd-cd4b-review*

Merged as #622 (51bb45cb) on main.

#### 2026-12-15T04:51:28Z

*herd-cd4b-review · kind: move · from: shaving · to: shorn · thread: ksQQhHhhFO-CTzugGf4P7DJbOJLOALadIJIBxBCA0aLJyrhJPreUvVwLftHG*

moved: shaving -> shorn

#### 2026-12-15T04:51:28Z

*herd-cd4b-review · kind: change*

`sightmap browser watch` streams component-query changes as JSON lines
