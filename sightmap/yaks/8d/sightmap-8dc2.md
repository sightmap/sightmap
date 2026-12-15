---
id: sightmap-8dc2
title: Observe mid-interaction state (drag in progress)
status: shorn
type: feature
priority: 2
created: '2026-11-16T21:48:50Z'
parent: sightmap-cd4b
tags:
- browser
- agent-pilot
source: https://github.com/sightmap/sightmap/issues/599
prs:
- https://github.com/sightmap/sightmap/pull/608
---

J4 step 5 checks what shows DURING a drag (hint 'Ordered by priority', column highlight, no drop line). The only way was to background 'browser drag --steps 80' and race an eval against it. Want drag --hold-ms N (pause before release, so snapshot/screenshot can run), or a --snapshot-before-release / --screenshot-mid flag.

#### 2026-12-03T23:56:31Z

*agent*

~12 checks need the pointer held mid-drag: `drag --hold` then `drag --release`, with expect in between.

#### 2026-12-07T21:41:55Z

*delta:sightmap*

Implemented on branch browser-verification-verbs (local only): drag --hold / drag --release; held pointer persists across CDP connections (verified), held point recorded on the page. See BRANCH-NOTES.md.

#### 2026-12-07T21:46:58Z

*delta:sightmap*

Final commit on branch browser-verification-verbs (local remote only, no PR): 97426f0f. Changeset browser-drag-hold.md.

#### 2026-12-07T22:06:21Z

*delta:App-Builder Bake-Off · kind: move · from: hairy · to: shaving · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAFwLw5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-12-11T00:06:02Z

*signals-design*

PR #608 opened (browser-verbs/drag-hold), in GitHub stack #613 on origin/main 6be51408. Needs Joel's approving review; not merged.

#### 2026-12-14T22:49:24Z

*herd-cd4b-review*

Claim (herd-cd4b-review): worker stack-fb-1 addresses Clint's and Indent's review feedback on PR #608 as a follow-up commit on its branch, restacked with gh stack. Scope and decisions are in the sightmap-cd4b batch note. Evidence: gofmt, go test ./..., skills drift check, plus the new CI-run unit tests named in the brief. The herd shears after merge.

#### 2026-12-14T23:21:38Z

*stack-fb-1*

Milestone: #608 follow-up committed as 84a3ebd2 on `browser-verbs/drag-hold` (not yet pushed).

Done: `ReleaseDrag` reads, releases, then deletes (the fake CDP records how many mouse events had been sent when the record was deleted, so the order is asserted); `TestDragHold_HoldAndRelease` from Clint's review; plain `drag` refused while one is held (`DragWith`, unit test and real-Chrome case); `--release` rejects `--steps`/`--from-offset`; `--hold` rejects `--settle`.

Decision: `drag --release` also rejects `--to-position`, which was the same kind of leftover shaping flag (it has a non-empty default, so the check uses `fs.Visit` to see whether it was given). Rejected: leaving it accepted and ignored, which is the surprise Clint's nit describes.

Decision: the hold check lives in `DragWith` (the library function) and not only in the CLI, so a `run` script and any other caller get the same refusal. `dragRecorder.script[0]` stopped being the prepare call, so the two older tests look it up with `prepareCall()`.

Decision: no fake-CDP test for a mouse event that fails mid-release (the fake cannot return an error for a method); the retryable order is asserted instead through the recorded event count at delete time.

#### 2026-12-15T00:14:58Z

*herd-cd4b-review*

Herd check: stack-fb-1 pushed 84a3ebd2 on PR #608. At the stack top (36ccfe2e) I re-ran gofmt, go vet, go test ./... and SIGHTMAP_CHROME_E2E=1 go test ./cmd/sightmap ./browser: all pass (the first combined Chrome run hung ./browser to its 600s timeout; three reruns — browser alone, cmd alone, both — passed, so recorded as a flake). Ready to merge with the stack.

#### 2026-12-15T05:13:50Z

*herd-cd4b-review*

Merged as #608 (a64a1ef2) on main, via an atomic squash stack merge after restacking onto main.

#### 2026-12-15T05:13:51Z

*herd-cd4b-review · kind: move · from: shaving · to: shorn · thread: ksQQhHhhFO-CTzugGf4P7DJbOJLOALadIJIBxBCA0aLJyrhJPreUvVwLftHG*

moved: shaving -> shorn

#### 2026-12-15T05:13:51Z

*herd-cd4b-review · kind: change*

`browser drag --hold` and `--release` let checks read the page mid-drag
