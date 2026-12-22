---
id: sightmap-cd4b
title: 'sightmap browser: open gaps in the primitive commands'
status: hairy
type: task
priority: 2
created: '2026-11-16T21:48:47Z'
tags:
- browser
- agent-pilot
prs:
- https://github.com/sightmap/sightmap/pull/564
- https://github.com/sightmap/sightmap/pull/565
- https://github.com/sightmap/sightmap/pull/566
---

Workarounds needed while validating a test app's journeys and rubric with sightmap browser at main@1bbc75f. One child per gap; each says what I had to do instead. Related earlier umbrella: [sightmap-530e](/sightmap/yaks/53/sightmap-530e.md) (an earlier agent-run test).

#### 2026-11-21T16:23:17Z

*Joel Webber · kind: move · from: hairy · to: shaving*

moved: hairy -> shaving

#### 2026-11-21T22:24:15Z

*agent*

locateForClick did scrollIntoView(inline:center), which scrolls overflow:hidden ancestors. A tooltip (500 ms hover) overflowing the toolbar widened it, the scroll moved the content, the tooltip closed, scroll snapped back, and the click landed 68px left (Display instead of Details). Fixed on branch click-stays-put (3d74a6e, stacked on expect-lists): on-screen targets are not scrolled; others use inline:nearest. Verified 4/4 alternating clicks on a test app's cycle Details toggle (was 1/2). Found by a pre-pass; the old check had worked around it with eval.

#### 2026-11-21T22:24:17Z

*agent*

Session started at http://localhost:6810/inbox; 'navigate /team/WEB/cycles?latency=0 --settle' printed nothing useful and the page stayed on /inbox (second relative navigate after the first). With the absolute URL it worked. Expected: resolve against the current origin, or fail loudly. Seen 2026-11-21 while smoke-testing the pre-pass binary (expect-lists).

#### 2026-11-21T22:24:34Z

*agent*

(The two notes above at 22:24 were meant for [sightmap-6a9d](/sightmap/yaks/6a/sightmap-6a9d.md) and [sightmap-f7ab](/sightmap/yaks/f7/sightmap-f7ab.md); ignore them here.)

#### 2026-11-24T17:51:58Z

*Joel Webber · kind: move · from: shaving · to: hairy*

moved: shaving -> hairy

#### 2026-11-24T18:04:23Z

*agent*

2026-11-24: #560 merged (squash, 8286231). Restacked the 9 follow-up branches onto main as a straight chain (navigate-redirect-wait < dom-has < expect-lists < click-stays-put < expect-query-negation < expect-geometry < run-variables < prop-presence < expect-timing, tip e688333), resolving main's review changes (first-operator-wins in propCondition, now also for numeric ops; slices.Sorted). go test ./... green, skills regenerated, no drift. Pushed (force-with-lease) to origin and local. No PRs yet. Old SHAs (bc69f75 etc.) are only in local records.

#### 2026-11-24T18:15:54Z

*agent · kind: move · from: hairy · to: shaving · child: sightmap-7422 · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAHRPMpIBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-11-24T18:16:01Z

*agent*

2026-11-24: the follow-ups to #560 are one GitHub stack, #567: PR #564 browser-fixes ([sightmap-7422](/sightmap/yaks/74/sightmap-7422.md), [sightmap-6a9d](/sightmap/yaks/6a/sightmap-6a9d.md)), PR #565 dom-has-pr ([sightmap-e4f7](/sightmap/yaks/e4/sightmap-e4f7.md)), PR #566 expect-affordances ([sightmap-8554](/sightmap/yaks/85/sightmap-8554.md) lists, [sightmap-4f8a](/sightmap/yaks/4f/sightmap-4f8a.md) query/negation, [sightmap-10af](/sightmap/yaks/10/sightmap-10af.md) geometry, [sightmap-1204](/sightmap/yaks/12/sightmap-1204.md) run variables, [sightmap-fe23](/sightmap/yaks/fe/sightmap-fe23.md) presence + timing). Old nine branch names deleted. Implemented children are shorn (7422 stays shaving until #564 merges); open gaps, ranked: 92b7, 5d4b, 07ee, fcfc, 4d89, then 10de/020b/2298/d402.

#### 2026-11-24T18:41:18Z

*agent*

Correction to the note above: the implemented children were sheared too early. They are back to shaving, each with its PR in `prs:`, and shear as their PRs merge:

- [sightmap#564](https://github.com/sightmap/sightmap/pull/564) (`browser-fixes`): [sightmap-7422](/sightmap/yaks/74/sightmap-7422.md), [sightmap-6a9d](/sightmap/yaks/6a/sightmap-6a9d.md)
- [sightmap#565](https://github.com/sightmap/sightmap/pull/565) (`dom-has-pr`): [sightmap-e4f7](/sightmap/yaks/e4/sightmap-e4f7.md)
- [sightmap#566](https://github.com/sightmap/sightmap/pull/566) (`expect-affordances`): [sightmap-8554](/sightmap/yaks/85/sightmap-8554.md), [sightmap-4f8a](/sightmap/yaks/4f/sightmap-4f8a.md), [sightmap-10af](/sightmap/yaks/10/sightmap-10af.md), [sightmap-1204](/sightmap/yaks/12/sightmap-1204.md), [sightmap-fe23](/sightmap/yaks/fe/sightmap-fe23.md)

#### 2026-11-25T03:46:24Z

*agent*

Review round on stack [#567](https://github.com/sightmap/sightmap/pull/564), 2026-11-25: all 11 review findings addressed, CI green, inline threads replied.

- [sightmap#564](https://github.com/sightmap/sightmap/pull/564) `08075b5`: one settle at a time per document; 1 s redirect floor; queued navigation drained at stop; click no-scroll by `__smFullyVisible`, plus a forced second scroll for a target inside an off-screen frame (the original click change had broken `TestFrameInteraction_Chrome`, an e2e test CI skips).
- [sightmap#565](https://github.com/sightmap/sightmap/pull/565) `4709af3`: `dom.has` added to the normative mask lists (schema.md, SEP-0009), `Element.HasAttr`, fixture 030, docs, validate tests, mode change dropped.
- [sightmap#566](https://github.com/sightmap/sightmap/pull/566) `1b56fbe`: `~` tolerance only for numbers, `--query` first operator wins, step name re-checked after expansion, `--for` tolerates a failed read.

#### 2026-12-03T05:43:34Z

*Joel Webber*

Merged sightmsp #564, #565, #566.

#### 2026-12-14T20:41:57Z

*signals-design*

State 2026-12-14: open PRs waiting on Joel's review: the browser-verbs stack #605-#612 (value, computed style, clipboard, drag hold, expect request, back/forward, storage, expect console; Clint approved all, his and the Indent bot's suggestions triaged in the 'Review feedback on the browser verbs stack' thread, five calls waiting on Joel), #614 settle across navigation (8d9a), #616 collector reattach (b33b), #618 browser stop exact profile (8a02), #620 intercept corpus-named requests (efda), #622 browser watch (a47b). local/integration (local-only branch) merges all of them on the stack top; ~/.local/bin/sightmap-int is its build and is what sightkick's checks and natural experiments currently need. Rebuild it after any PR changes.

#### 2026-12-14T22:48:39Z

*herd-cd4b-review*

Review-feedback batch (herd-cd4b-review): Clint approved PRs 605–612 (stack), 614, 616, 618, 620, 622, with feedback. Triage and fan-out:

- stack worker `stack-fb-1`: 605 (sightmap-b688), 606 (sightmap-5d4b), 607 (sightmap-73d1), 608 (sightmap-8dc2), 609 (sightmap-e2a9), 610 (sightmap-b0c4), 611 (sightmap-5a7e), 612 (sightmap-07ee), bottom-up, one follow-up commit per branch, `gh stack rebase`/`submit`
- `settle-fb-1`: 614 (sightmap-8d9a)
- `collector-fb-1`: 616 (sightmap-b33b)
- `stop-fb-1`: 618 (sightmap-8a02)
- `intercept-fb-1`: 620 (sightmap-efda)
- `watch-fb-1`: 622 (sightmap-a47b)

Model: mid tier (Sonnet 5.5) for every worker. Workers push follow-up commits to their PR branches; nobody merges. Yaks are sheared by the herd after merge.

Decisions taken by the herd (flagged to Joel):

- 605: a declared corpus `value` owns the name even when it resolves to nothing (no AX fall-through), per schema.md "SDKs MUST prefer a declared value".
- 609: `--count N` keeps "passes once N match"; docs say so and show the `--for` follow-up (Clint's wording).
- 612/609: a zero/upper-bound count over a window the ring buffer has evicted from fails as inconclusive, for console and requests alike.
- 620: new-tab auto-attach (Target.setAutoAttach) is not done here; document that a rule covers tabs open when added plus later tabs from the next poll; follow-up yak. `/inject` Origin gap: follow-up yak.

#### 2026-12-14T22:56:10Z

*herd-cd4b-review*

Batch spawned (all `claude-sonnet-5-5`, base: each PR's current head on origin).

Follow-ups filed: sightmap-81ac (intercept new-tab auto-attach), sightmap-3529 (/inject Origin check).

#### 2026-12-15T00:15:03Z

*herd-cd4b-review*

Batch complete. All 13 PRs have review follow-ups pushed and checked by the herd: 614, 616, 620, 622 and the 605–612 stack ready to merge; 618 ready once its Linux CI run is green. One flake seen: the first combined real-Chrome run at the stack top hung `go/browser` to its timeout; three reruns passed. Real-Chrome tests need the thread on Unrestricted (Relaxed aborts Chrome); every worker and the herd switched back to Relaxed after.

#### 2026-12-15T05:13:57Z

*herd-cd4b-review*

All 13 review-batch PRs merged: 605, 614, 616, 618, 620, 622 individually; 606–612 restacked onto main by the herd (conflicts with 614/616/620/622, all additive; forgetTab kept as a locking wrapper; a flaky console-flood e2e test fixed in its own commit) and merged with `gh stack merge --squash` as b724c82e. Every PR's yak is shorn.

Still open under this umbrella: follow-ups sightmap-81ac and sightmap-3529 plus the older unstarted gaps, so it stays shaving.

#### 2026-12-16T21:28:35Z

*Joel Webber · kind: move · from: shaving · to: hairy*

moved: shaving -> hairy

#### 2026-12-22T21:50:19Z

*yak-tidy-2212 · kind: move · from: hairy · to: shaving · child: sightmap-050f · thread: ksQQra4Mqt-1RaqlOPxk4d5HZJLOAMg8P5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-12-22T22:18:25Z

*yak-tidy-2212*

Regrouped 2026-12-22: device gaps moved to [sightmap-5e6c](/sightmap/yaks/5e/sightmap-5e6c.md), library exports to [sightmap-2acd](/sightmap/yaks/2a/sightmap-2acd.md), spec/authoring items to the top level. What stays here is the browser commands themselves. d402, 2298 and 33b3 go away if [sightmap-afb5](/sightmap/yaks/af/sightmap-afb5.md) retires `run` and shrinks `expect`.

#### 2026-12-22T22:19:56Z

*Joel Webber · kind: move · from: shaving · to: hairy*

moved: shaving -> hairy
