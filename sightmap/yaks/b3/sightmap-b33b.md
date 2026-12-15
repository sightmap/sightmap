---
id: sightmap-b33b
title: devtools collector stopped recording after repeated clear-storage/reload cycles
status: shorn
type: task
priority: 3
created: '2026-12-08T02:15:55Z'
parent: sightmap-cd4b
tags:
- plumb-pilot
source: https://github.com/sightmap/sightmap/issues/615
prs:
- https://github.com/sightmap/sightmap/pull/616
---

Seen once by sightkick's signal driver: after several clear-storage + reload cycles in one session the network and console logs stopped growing while the app kept working; a fresh session fixed it. Not reproduced yet. The driver now probes liveness before each run.

#### 2026-12-12T17:12:02Z

*signals-design*

Root cause confirmed: a tab's per-tab CDPConn websocket ended while the target stayed listed (readLoop closed conn.done, but drain never selected on it), so the tab stayed in c.tabs and syncTabs never reattached. Not related to clear-storage/reload cycles or to cross-process navigation: a real-Chrome test shows a cross-site navigation keeps the target id and the connection. Fix in PR #616: syncTabs detaches a tab whose connection is closed (stderr log) and reattaches it in the same pass, re-applying persistent scripts. Fake-browser and real-Chrome tests both fail on main and pass with the fix. Collector is the only long-lived per-tab connection holder. Awaiting Joel's review; not merged. Existing sessions started from an older build need a restart to get the fix.

#### 2026-12-14T20:41:55Z

*signals-design · kind: move · from: hairy · to: shaving · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAJm69pIBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-12-14T20:41:56Z

*signals-design*

PR https://github.com/sightmap/sightmap/pull/616 is open and waiting on Joel's review (2026-12-14). Until it merges, local/integration in Joel's sightmap checkout combines it with the other open PRs; ~/.local/bin/sightmap-int is built from that branch. Shear when the PR merges.

#### 2026-12-14T22:49:31Z

*herd-cd4b-review*

Claim (herd-cd4b-review): worker collector-fb-1 addresses Clint's and Indent's review feedback on PR #616 as a follow-up commit pushed to its branch. Scope and decisions are in the sightmap-cd4b batch note. Evidence: gofmt, go test ./..., plus the new CI-run tests named in the brief. The herd shears after merge.

#### 2026-12-14T23:06:32Z

*collector-fb-1*

Real Chrome (159, headless=new, same-document reattach): **it duplicates.** With the dedupe disabled, `TestCollector_RecordsThroughNavigationAndReattach_Chrome` fails with `console "on-b" recorded 2 times after the reattach (all: [on-a on-b on-b after-reattach])`. So Clint's and Indent's concern was right: `Runtime.enable` on the new connection replays the stored console messages.

Pushed `c8edece9` to `fix/collector-closed-conn`:

- per-tab console mark in `collector.go`, with a fake-CDP test that replays on `Runtime.enable`;
- Chrome test asserts `on-b` and `after-reattach` are recorded exactly once;
- `detachTabs(listed)` has no callback now;
- the collector tests use `waitFor`.

#### 2026-12-14T23:06:34Z

*collector-fb-1*

Decision: dedupe the replay per tab with a mark of (newest recorded `Ts`, count of entries by level+text at exactly that `Ts`), armed on each attach. A replayed entry is dropped if older than the mark, or at the mark with count left. Anything newer is recorded, so outage messages still arrive. Edge case: identical messages in the same millisecond. Counting keeps a legitimate repeat in that millisecond (two `console.log("x")` in one tick) from collapsing, as a bare "not newer" would. The residual gap is that a message logged in the mark's millisecond during the outage, with the same level and text as one already recorded at that millisecond, is mistaken for the replay and dropped. Another gap is that Chrome's replay is bounded, so entries it no longer stores can't be recovered. `Ts` is `int64(timestamp)` in ms, as already parsed.

#### 2026-12-14T23:06:35Z

*collector-fb-1*

Decision: the mark is kept across a detach of a still-listed tab (that is the reattach case) and deleted when the target is no longer listed, so it doesn't leak for closed tabs. It lives on the Collector under `c.mu`, next to the console ring, rather than on `tabColl` (which dies with the detach).

#### 2026-12-14T23:06:36Z

*collector-fb-1*

Decision: kept the changeset a patch and added one sentence about the replay not being recorded twice.

#### 2026-12-14T23:08:00Z

*herd-cd4b-review*

Herd check: collector-fb-1 pushed c8edece9. Real Chrome confirmed the duplicate (`on-b` twice) before the fix; the worker ran the Chrome collector tests under an Unrestricted switch and they pass. Re-ran `go test -race ./browser -run Collector`: ok.

Review note: `isReplay` drops any entry with `Ts` older than the tab's mark at all times, not only during the replay after an attach. An out-of-order arrival (e.g. a worker's message timestamped earlier than one already recorded) would be dropped in normal operation. Minor; flag to Joel rather than rework.

#### 2026-12-14T23:10:19Z

*collector-fb-1*

Decision: gate the drop on a per-tab replay window. `attachTab` opens it (`replaying`, with `skip` copied from `seen`) and the first entry newer than the mark closes it, because Chrome replays in timestamp order. Outside the window every entry is recorded, including one stamped slightly before the mark (exception, worker or iframe message). This corrects the first version, which dropped `Ts < mark` at all times despite the note saying it was armed on attach. Residual edge: the window stays open until an entry newer than the mark arrives, so if the replay is empty or ends exactly at the mark, a live out-of-order entry in that gap is dropped. Pushed as a second follow-up commit with a fake-CDP test (healthy connection, older entry still recorded; it fails when the gate is removed).

#### 2026-12-14T23:14:13Z

*herd-cd4b-review*

Herd: 2269f6ce gates the older-than-mark drop on the replay window; new out-of-order test. Re-ran -race collector tests: ok. Ready to merge.

#### 2026-12-15T04:51:23Z

*herd-cd4b-review*

Merged as #616 (9460b311) on main.

#### 2026-12-15T04:51:23Z

*herd-cd4b-review · kind: move · from: shaving · to: shorn · thread: ksQQhHhhFO-CTzugGf4P7DJbOJLOALadIJIBxBCA0aLJyrhJPreUvVwLftHG*

moved: shaving -> shorn

#### 2026-12-15T04:51:23Z

*herd-cd4b-review · kind: change*

The devtools collector reattaches a tab whose connection closed, without recording replayed console messages twice
