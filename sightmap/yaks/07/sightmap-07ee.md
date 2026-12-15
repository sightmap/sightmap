---
id: sightmap-07ee
title: 'browser run: no console step (assert no errors / read console) and no tabs resize step'
status: shorn
type: feature
priority: 2
created: '2026-11-24T02:15:01Z'
parent: sightmap-cd4b
tags:
- browser
- agent-pilot
source: https://github.com/sightmap/sightmap/issues/603
prs:
- https://github.com/sightmap/sightmap/pull/612
---

#### 2026-11-24T02:15:24Z

*agent*

run scripts can't assert 'no console errors' while a page renders (7 gallery checks hooked console in an iframe via eval), and tabs resize isn't a run step (checks needing a short viewport added filler data instead). Want: an 'expect --console-errors 0' (or 'console --errors --since-step') step and 'tabs resize W H' allowed in run.

#### 2026-12-03T23:56:31Z

*agent*

~12 checks need a console assertion: `expect --console error [--text] [--count]` or `--no-console-errors` over a step range.

#### 2026-12-07T21:36:14Z

*delta:sightmap*

Console half implemented on branch browser-verification-verbs (local only): expect --console LEVEL [--console-text] [--count] [--since navigate|step|run|start]. The tabs resize run step half of this yak is NOT done. See BRANCH-NOTES.md.

#### 2026-12-07T21:46:56Z

*delta:sightmap*

Final commit on branch browser-verification-verbs (local remote only, no PR): c9f48f69 (console half only; tabs resize run step still open). Changeset browser-expect-console.md.

#### 2026-12-07T22:06:12Z

*delta:App-Builder Bake-Off · kind: move · from: hairy · to: shaving · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAFwLw5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-12-11T00:06:05Z

*signals-design*

PR #612 opened (browser-verbs/expect-console), in GitHub stack #613 on origin/main 6be51408. Needs Joel's approving review; not merged.

#### 2026-12-14T22:49:28Z

*herd-cd4b-review*

Claim (herd-cd4b-review): worker stack-fb-1 addresses Clint's and Indent's review feedback on PR #612 as a follow-up commit on its branch, restacked with gh stack. Scope and decisions are in the sightmap-cd4b batch note. Evidence: gofmt, go test ./..., skills drift check, plus the new CI-run unit tests named in the brief. The herd shears after merge.

#### 2026-12-14T23:49:55Z

*stack-fb-1*

placeholder-do-not-use

#### 2026-12-14T23:50:10Z

*stack-fb-1*

Correction: the note above reading "placeholder-do-not-use" was written by mistake while checking the yaks CLI. It carries no information; ignore it. The real #612 notes follow when that PR is worked.

#### 2026-12-14T23:56:30Z

*stack-fb-1*

Milestone: #612 follow-up committed as 36ccfe2e on `browser-verbs/expect-console` (not yet pushed). Real-Chrome `TestExpectConsole*` pass, including a 1200-message flood that evicts an early error.

Done: console ring evictions tracked per tab with level (`consoleEvictions`, `ConsoleRead`, `droppedInWindow` on `/devtools/console`), the truncated-history rule shared with 609 (`countHoldsOverWindow`/`inconclusive`), docs suggestions (`--since run` in the `--request` paragraph, the windows in the `--console` paragraph), noun-first wording with `containing ...` after it, `(N other messages in the window: ...)` for every level.

Decision: a console drop counts against a query only if its level could have matched it (a dropped `log` does not make an error check inconclusive; `any` counts them all). Text filters are not applied to drops, because the dropped message's text is gone, so the count can overstate what was lost but never understate it. Rejected: counting every drop in the tab's window, which would make `--console error --count 0` inconclusive on any noisy page.

Decision: when merging 609 into 612 (`navTs` is the console's page-load boundary), the time boundary moves together with `navIndex` on commit: `navCandidate` carries both the request index and its time, and a commit with no Document request of its own (bfcache restore) takes the time of the commit. Rejected: leaving `navTs` set from the Document request, which would have kept the old uncommitted-navigation bug for the console only.

Decision: in the "exactly N" truncated case a failing exact count stays an ordinary failure; only a count that would pass on the retained messages is reported inconclusive.

#### 2026-12-15T00:15:02Z

*herd-cd4b-review*

Herd check: stack-fb-1 pushed 36ccfe2e on PR #612. At the stack top (36ccfe2e) I re-ran gofmt, go vet, go test ./... and SIGHTMAP_CHROME_E2E=1 go test ./cmd/sightmap ./browser: all pass (the first combined Chrome run hung ./browser to its 600s timeout; three reruns — browser alone, cmd alone, both — passed, so recorded as a flake). Ready to merge with the stack.

#### 2026-12-15T05:13:55Z

*herd-cd4b-review*

Merged as #612 (b724c82e) on main, via an atomic squash stack merge after restacking onto main.

#### 2026-12-15T05:13:56Z

*herd-cd4b-review · kind: move · from: shaving · to: shorn · thread: ksQQhHhhFO-CTzugGf4P7DJbOJLOALadIJIBxBCA0aLJyrhJPreUvVwLftHG*

moved: shaving -> shorn

#### 2026-12-15T05:13:56Z

*herd-cd4b-review · kind: change*

`browser expect --console` asserts what the page logged; `--since run` windows a whole script
