---
id: sightmap-d7ff
title: 'browser drag: scroll the target into view and use live geometry, like click'
status: shorn
type: bug
priority: 3
created: '2026-11-14T13:16:42Z'
---

#### 2026-11-14T13:16:43Z

*agent*

Follow-up from PR #552 ([sightmap-a672](/sightmap/yaks/a6/sightmap-a672.md)). go/browser/actions.go Drag() takes the press point from the node's recorded snapshot bounds and sends mouseMoved/pressed/moved/released at bounds-center and center+delta. click/hover in #552 instead scroll the element into view, re-measure live layout, and refuse when the point is covered. Drag still does neither, so dragging anything below the fold (or after the page scrolled since the snapshot) presses on whatever is there now, and in an iframe the recorded bounds can be stale too. Fix: reuse the click path's live target (scroll into view, re-measure, coverage check) for the press point; optionally move in a few steps so drag libraries that need intermediate pointermove events see them.

#### 2026-11-14T23:11:55Z

*agent*

In draft PR https://github.com/sightmap/sightmap/pull/556 (branch interact-fixes, stacked on #552). Installed from 52e184c; live: fill of a date input inside a widget set 2027-04-17 correctly. Open: TestFrameInteraction_Chrome flakes (1/20 on #552 base, 5/20 on #556 under load ~15) — all clicks in a failing run miss the nested OOPIF; worker asked to make clicks verify hit-testing before dispatch.

#### 2026-11-15T00:03:42Z

*agent*

PR #556 now c420853: clicks/hover/drag into a cross-process frame dispatch on that frame's own CDP session (top-session dispatch could land nowhere: getNodeForLocation empty, never recovers); test harness port race fixed (--remote-debugging-port=0). Re-verified here: TestFrameInteraction_Chrome+TestFrameHover_Chrome -count=20 → 0 failures at load ~13–30 (was 5/20). Installed from c420853.

#### 2026-12-22T21:50:35Z

*yak-tidy-2212*

Already fixed upstream: 3b81dbe3 (#554): drag scrolls into view and moves in steps; #624 waits for the target to stop moving. Found in a triage of open browser yaks against v0.43.0 (code inspection).

#### 2026-12-22T21:50:35Z

*yak-tidy-2212 · kind: move · from: hairy · to: shaving · thread: ksQQra4Mqt-1RaqlOPxk4d5HZJLOAMg8P5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-12-22T21:50:36Z

*yak-tidy-2212 · kind: move · from: shaving · to: shorn · thread: ksQQra4Mqt-1RaqlOPxk4d5HZJLOAMg8P5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: shaving -> shorn

#### 2026-12-22T21:50:36Z

*yak-tidy-2212 · kind: change · section: none*

No user-facing change.