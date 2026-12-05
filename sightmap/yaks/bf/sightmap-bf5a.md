---
id: sightmap-bf5a
title: browser fill mangles <input type=date> (types digits into segments)
status: shorn
type: bug
priority: 2
created: '2026-11-14T13:33:32Z'
---

#### 2026-11-14T13:33:33Z

*voyager-design*

Seen with PR #552's build, inside a Kite widget (TripPanel date editor): 'sightmap browser fill 6_28 2027-04-16' on <input type=date value=2027-04-09> left value='270416-04-09'. fill types characters with Input.dispatchKeyEvent, which Chrome routes into the date control's segmented editor (year/month/day), so typing a full ISO date overflows the year segment. Not frame-specific: the same happens in a top document. Fix: for type=date/time/datetime-local/month/week/color/range, set the value with the native setter + input/change events (the ClearAndFill path already has the setter), then verify. Workaround used: a raw-CDP native-setter helper.

#### 2026-11-14T23:11:54Z

*voyager-design*

In draft PR https://github.com/sightmap/sightmap/pull/556 (branch interact-fixes, stacked on #552). Installed from 52e184c; live: fill of a date input inside a Kite widget set 2027-04-17 correctly. Open: TestFrameInteraction_Chrome flakes (1/20 on #552 base, 5/20 on #556 under load ~15) — all clicks in a failing run miss the nested OOPIF; worker asked to make clicks verify hit-testing before dispatch.

#### 2026-11-15T00:03:41Z

*voyager-design*

PR #556 now c420853: clicks/hover/drag into a cross-process frame dispatch on that frame's own CDP session (top-session dispatch could land nowhere: getNodeForLocation empty, never recovers); test harness port race fixed (--remote-debugging-port=0). Re-verified here: TestFrameInteraction_Chrome+TestFrameHover_Chrome -count=20 → 0 failures at load ~13–30 (was 5/20). Installed from c420853.

#### 2026-11-16T17:48:23Z

*voyager-design*

Landed in #556 (518a11c): fill sets date-like inputs (date, time, datetime-local, month, week, color, range) by value.

#### 2026-11-16T17:48:23Z

*voyager-design · kind: move · from: hairy · to: shorn · thread: ksQQHiRelO5QRkC1fvHa0bKeApLOAFtemZIBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shorn
