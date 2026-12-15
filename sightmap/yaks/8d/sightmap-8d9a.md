---
id: sightmap-8d9a
title: 'browser: --settle waits across a navigation the action caused'
status: shorn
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

#### 2026-12-14T23:03:17Z

*settle-fb-1*

Pushed 83c18022 to browser-verbs/settle-across-navigation (PR #614 review follow-up).

- Decision: moved the retry loop out of `WaitSettled` into `settleLoop(ctx, budget, settleEnv{now, sleep, once})` so the budget behaviour is unit-testable with a fake clock and no Chrome. `WaitSettled` keeps its signature.
- Decision: the retry pause is `min(50ms, remaining)` and the deadline is rechecked after the pause as well as before it. When the budget is spent the result is `{Quiet:false, Elapsed: total}` with a nil error, so `settleAfter` prints "still changing after Nms".
- Decision: the first watch always runs, even with a zero budget, as before. Only retries are gated.
- Decision: did not change `waitSettledOnce`'s own `max+5s` CDP timeout. The retry gate bounds the loop, and one watch is already capped by the budget it is given.
- Decision: did not append a `## Review follow-up` section to the PR body (optional).
- Checks: gofmt clean, go vet clean, go test ./... passes, skills regenerate with no drift, new unit tests pass.
- Skipped: `SIGHTMAP_CHROME_E2E=1 go test ./browser -run Settle`. Chrome aborts at launch inside the Delta sandbox ("Chrome never wrote its DevToolsActivePort"; a direct launch gives Abort trap: 6), so all three Chrome settle tests time out at 60s. That is not caused by this change.
- Friction: `yaks whoami --set` fails in the sandbox (cannot write the clone's git config), so I used the YAKS_ACTOR env var. The sandbox also blocks Chrome and unix sockets, so the first `go test ./...` showed `./device` probe failures that passed on the rerun.

#### 2026-12-14T23:06:54Z

*herd-cd4b-review*

Herd check: settle-fb-1 pushed 83c18022 (settleLoop with injectable clock; budget-bounded retry; Quiet=false on spent budget; TestDocumentGone, TestSettleLoop). Unit tests pass. Real-Chrome Settle tests can't run in the Delta sandbox (Chrome: 'never wrote its DevToolsActivePort' / Abort trap 6) — needs a run outside the sandbox before merge.

#### 2026-12-14T23:14:12Z

*herd-cd4b-review*

Herd: real-Chrome Settle tests on 83c18022 pass (ShadowDOM, AcrossNavigation, XHRThrow, run under a temporary Unrestricted switch). Ready to merge.

#### 2026-12-15T04:51:21Z

*herd-cd4b-review*

Merged as #614 (aa47f167) on main.

#### 2026-12-15T04:51:22Z

*herd-cd4b-review · kind: move · from: shaving · to: shorn · thread: ksQQhHhhFO-CTzugGf4P7DJbOJLOALadIJIBxBCA0aLJyrhJPreUvVwLftHG*

moved: shaving -> shorn

#### 2026-12-15T04:51:22Z

*herd-cd4b-review · kind: change*

`--settle` waits across a navigation the action caused instead of failing, within the same cap
