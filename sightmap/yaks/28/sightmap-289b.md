---
id: sightmap-289b
title: browser click/fill in a background tab silently does nothing; act on the target tab or say so
status: shorn
type: bug
priority: 2
created: '2026-11-14T13:33:34Z'
---

#### 2026-11-14T13:33:35Z

*voyager-design*

Seen with PR #552's build, multi-tab session (Kite + Voyager tabs). 'click --tab <voyager tab>' on an Undo button printed 'clicked 178 @ (1255,466)' but nothing happened (server state unchanged); after 'browser front --tab' the same click worked. Likewise fill on Kite's input while its tab was hidden: the click didn't focus (document.activeElement stayed BODY, visibilityState=hidden), so 'fill' reported the field empty and suggested --clear, and --clear then threw 'JS exception: Uncaught' from __smClearActiveElement (activeElement=BODY). Input.dispatchMouseEvent goes to the visible/active target; a background tab gets no hit-testing/focus. Fix: when --tab names a hidden tab, foreground it first (Page.bringToFront, as 'front' does) or refuse with a clear error; make __smClearActiveElement tolerate a non-input activeElement and report it; verify a click had an effect where cheap (focus for fill). Related: hidden-tab rAF throttling note in actions.go.

#### 2026-11-14T23:11:54Z

*voyager-design*

In draft PR https://github.com/sightmap/sightmap/pull/556 (branch interact-fixes, stacked on #552). Installed from 52e184c; live: fill of a date input inside a Kite widget set 2027-04-17 correctly. Open: TestFrameInteraction_Chrome flakes (1/20 on #552 base, 5/20 on #556 under load ~15) — all clicks in a failing run miss the nested OOPIF; worker asked to make clicks verify hit-testing before dispatch.

#### 2026-11-15T00:03:42Z

*voyager-design*

PR #556 now c420853: clicks/hover/drag into a cross-process frame dispatch on that frame's own CDP session (top-session dispatch could land nowhere: getNodeForLocation empty, never recovers); test harness port race fixed (--remote-debugging-port=0). Re-verified here: TestFrameInteraction_Chrome+TestFrameHover_Chrome -count=20 → 0 failures at load ~13–30 (was 5/20). Installed from c420853.

#### 2026-11-16T17:48:21Z

*voyager-design*

Landed in #556 (518a11c): input commands foreground a hidden tab. Not reproduced before the fix; see sightmap-<bgtab follow-up> for keeping or dropping it.

#### 2026-11-16T17:48:22Z

*voyager-design · kind: move · from: hairy · to: shorn · thread: ksQQHiRelO5QRkC1fvHa0bKeApLOAFtemZIBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shorn

#### 2026-11-16T17:48:37Z

*voyager-design*

Follow-up on whether to keep that fix: [sightmap-7dcd](/sightmap/yaks/7d/sightmap-7dcd.md).
