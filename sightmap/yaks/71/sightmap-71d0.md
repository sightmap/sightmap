---
id: sightmap-71d0
title: 'Experiment: flag for human-like interactions'
status: shorn
type: idea
priority: 3
created: '2026-12-16T21:35:14Z'
---

Add a global flag (eg, `--human` or whatnot) to `sightmap browser|device` commands, that adds realistic interpolation among actions, so that the resulting session looks more "real". Eg:
- Mouse moves between clicks, hovers, focus, et al.
- Scrolling to elements before interacting with them.
- Interpolating scroll positions.
- Spread out keypresses for typing.
- Realistic jitter and overshoot.

#### 2026-12-16T21:36:59Z

*Joel Webber · kind: move · from: hairy · to: shaving*

moved: hairy -> shaving

#### 2026-12-16T21:45:27Z

*delta:Doppelganger*

## Investigation: where human-like input would go, and where simulacra's idle time comes from

### Where sightmap browser sends input today (go/browser/actions.go)

Every pointer action ends at one place, `mousePoint.send` → CDP `Input.dispatchMouseEvent`:

- `click`: one `mouseMoved`, then `mousePressed`/`mouseReleased` back to back, at the element's exact centre. There's no path, no pause and no hold.
- `hover`: one `mouseMoved` to the centre.
- Before either, `locateForClick` → `__smLocateWhenStill` (actions.js) calls `scrollIntoView({block: "center", behavior: "instant"})`. The page jumps.
- `scroll` (`ScrollBy`): `window.scrollBy` through eval. CDP `mouseWheel` was dropped because it races renderer teardown (comment at `ScrollBy`).
- `type`/`fill`: `typeText` sends a keyDown/keyUp pair for each rune with no delay. `fill` first tries `fillNative` (date, colour and range inputs get their value set directly), then click → select all → `typeText`.
- `drag`: its own path code (`dragWith`), which already holds state across commands in a page global (`__smDragHeld`).

So a humaniser has four entry points: `mousePoint.send`/`click`/`hover`, the scroll in `__smLocateWhenStill`, `ScrollBy`, and `typeText`.

**Who calls it.** sightkick runs every act by starting the CLI once per action (`internal/signals/backend.go`: `browser click|hover|fill|keys`), and fs-simulacra goes through sightkick. So an **environment variable** (`SIGHTMAP_HUMAN=1`, plus a seed) alongside the `--human` flag would reach simulacra with no sightkick or simulacra change.

**Cursor state.** Each command is a new process with a new CDP connection, and CDP can't report where the mouse is. A path needs a starting point, so the last cursor position has to persist. Options:
- a page global (like `__smDragHeld`), which is lost on navigation;
- a file beside `.sightmap/.session`, which every command can already find through `--sightmap-dir`.

Lean: the file.

### Proposed behaviours (seeded, so a run can be replayed)

- **Pointer path:** from the last position to a random point inside the target (Gaussian around the centre, clipped to the box), along a curved minimum-jerk path. Duration follows Fitts's law. `mouseMoved` events at about 60 Hz. Far targets overshoot and correct.
- **Arrival:** a short pause before pressing, and a press-to-release hold of about 60–140 ms. After moving, check the hit again; if the target moved, re-aim.
- **Scrolling:** replace the instant `scrollIntoView` with eased steps (wheel-sized increments with real time between them). Keep JS scrolling, because wheel events have the race noted above.
- **Typing:** a lognormal delay between keys, longer at word boundaries. Typos with backspace come later and stay off by default, since `fill` checks the value afterwards.
- **Idle:** a separate verb (`browser idle --ms N`) that drifts the cursor and sometimes scrolls while reading. Simulacra would call it during dwell (below).
- **Device:** the same model later, via the device helper's touch and type paths.

**Cost:** an act takes seconds rather than milliseconds, so sightkick's `wait-ms` and simulacra's step timings need headroom.

### Where the empty time in simulacra replays comes from

Measured on run `s4001-20261216T211249` (A4-001, 22 steps, 645 s wall):

| Phase | Total | Median per step |
|---|---|---|
| dwell (persona think time, slept on purpose) | 370 s (57%) | 4.2 s |
| observe (snapshot ~2 s + screenshot + digest), by subtraction | ~140 s (22%) | ~6 s |
| act (`signals run`) | 93 s (14%) | 3.3 s |
| model call (`think_ms`) | 42 s (7%) | 1.8 s |

So the model call isn't the main gap. `internal/loop/loop.go` sleeps the drawn dwell **after** observe, think and act, so the ~8 s of machine time per step is added on top of the human pause the persona was meant to have.

Options, cheapest first:
1. **Dwell absorbs machine time** (simulacra, a few lines): sleep `max(0, dwell − (observe + think))` and record both. Gaps then match the persona's measured pauses whenever the dwell is longer than the overhead, which a median of ~4 s and a tail up to 60 s mostly ensures.
2. **Fill the dwell** with `browser idle`, so a pause looks like reading rather than a frozen tab. Fullstory's active-time and inactivity skipping then treat it the way they treat a person's.
3. **Fake the page clock** with CDP `Emulation.setVirtualTimePolicy` (`pause` during the model call, then let it advance). This freezes `Date`/`performance.now` and timers, so fs.js timestamps skip the gap. Only the model call is safe to pause: observe needs the page's timers to run (settling, animations). That makes it worth ≤2 s per step. Server-side handling of client-clock drift is also unverified. Defer.

#### 2026-12-16T22:03:57Z

*delta:Doppelganger*

## Decisions (Joel, 2026-12-16)

- **No environment variable.** `--human` (plus a seed) is the only switch. `sightkick signals run` gets its own `--human` and passes the flag to each `sightmap browser` call. It also spaces the acts within a procedure with jitter. Filed as sightkick-2279 in the sightkick farm.
- **The sightmap daemon owns cursor state**, not a file beside `.session`. Actions connect to CDP directly, but the daemon already has an HTTP API that commands reach through `daemonBaseURL` (`cmd_browser_inject.go`). A small cursor endpoint there (read the last position, record the new one) keeps it with the browser's lifetime.
- **No idle filler during dwell.** Moving the mouse during a pause would invent behaviour the model didn't choose, and it would defeat Fullstory replay's skip-inactivity. A pause stays a pause.
- **The dwell absorbs machine time:** done in fs-simulacra (`internal/loop/loop.go`, below).
- **Fake page clock** (`Emulation.setVirtualTimePolicy`): kept in reserve. Joel says ingestion mostly trusts the client's relative timestamps and keeps time monotonic, and fs.js uploads bundles on an in-page timer. So pausing the page clock during the model call should simply remove that time, leaving only drift between bundle time and server time.

## fs-simulacra: the dwell is the pause until the next action

`loop.go` used to sleep the drawn dwell after observe, think and act. It now records when the pause ends after an act or a blocked step, and sleeps only what is left just before the next thing the shopper does: an act, blocked, done, leaving, or running out of patience. The harness caps (budget, wall clock) still end a run at once. The record gains `slept_ms` beside `dwell_ms`. `TestDwellAbsorbsThinkTime` checks both cases with a fake clock: a model call shorter than the dwell (the gap equals the dwell) and one longer (the gap equals the model time, nothing slept).

#### 2026-12-17T02:11:12Z

*delta:Doppelganger*

## First cut built end to end (2026-12-17)

**sightmap**, branch `joel/human-input`, commit `bedb1aad` (local, not pushed):
- `click`, `hover`, `fill`, `keys`, `keypress` and `scroll` take `--human` and `--seed`.
- `go/browser/human.go`:
  - The pointer moves along a bowed cubic Bezier with minimum-jerk easing, timed by Fitts's law, to a point inside the target (Gaussian around the centre, clipped to the middle half). Long moves overshoot half the time.
  - A click pauses about 90 ms on arrival and holds the button about 85 ms.
  - A target the window must scroll to is reached in eased flicks of 350–900 px.
  - Typing has a lognormal gap between keys, longer after spaces and punctuation, with an occasional pause. Each key is held about 70 ms.
- The hook is one field, `CDPConn.human`. `mousePoint.click/hover`, `reachablePoint`, `ScrollIntoView`, `ScrollBy` and `typeText` check it, so every caller of those gets the behaviour.
- The daemon serves `/cursor` (GET/PUT), so each command starts where the last one left the pointer.
- Tests: `TestHuman*` in `go/browser/human_test.go` (paths end on the target, bow, are deterministic per seed, and stay inside the box). `go test ./browser ./cmd/sightmap` passes. The JS jest suite was not run, because there's no `node_modules` here.

**sightkick**, branch `joel/human-pace`, commit `bc13bb0` (local): `signals run --human --seed`.
- Before every act except the first there's a lognormal pause (median 600 ms, 150 ms–3 s).
- Each sightmap input command gets `--human --seed N`.
- Test: `TestHumanPacePausesBetweenActs`. `go test ./...` passes.

**fs-simulacra** (uncommitted in mn): `--human` / `HUMAN=1` passes `--human --seed <run seed·1000+step>` to `signals run`.

### Problems found in live runs, and fixed

1. **Page-level `scroll-behavior: smooth`.** Meridian sets it, so every per-frame `scrollBy` animated on its own, and `locate` then waited up to 2 s for the target to stop moving. A click took 9 s. Fix: `behavior: 'instant'` on each step, plus a frame ticker that subtracts the CDP call time from each frame. A click now takes about 1–2 s.
2. **Hover revealed Quick Add under the pointer.** Step 13 of run `s4001-20261217T013813`: a `ViewProduct` click on a ProductCard landed on its hover-revealed "Add to Cart" button. The button sits at about (201..330, 301..334) inside a 342x425 card, and the aim jitter reaches that far. The step was recorded as a failed view_product, but it actually added to the cart. Fix: `__smAimMark`/`__smAimCheck` (actions.js). Before setting off, the click records which control is under the aim point; on arrival it checks that the same control is still there, and if not, moves on to a point of the target where it is. The record is a WeakRef in a page global, so nothing is added to the DOM. In 12 seeds, the card click navigated to the product every time.
   - A JS bug hit along the way: a top-level `const` in actions.js breaks every eval after the first, because the file is evaluated again with every action. It's now a function.
3. **The observer read the page too soon after an act.** Because the dwell now absorbs machine time, the observer reads straight after an act. One run's batched `get --count` came back short while a navigation was landing (`observe failed: get --count: no count for "CheckoutLink"`). Fix: the observer reads the counts again after 500 ms, up to twice.

### Result

Run `s4001-20261217T020008`: A4-001, seed 4001, headed, `HUMAN=1`, captured locally.
- 23 steps, all ok, ended `goal`, ordered `MO-CSZCNB87`. Wall time 617 s: dwell 420 s (73%), of which 318 s was slept; acting 108 s; model calls 44 s.
- The model's own behaviour included a nice human moment: it noticed the cart showed 2 of the jacket and reduced it to 1 before checking out.
- Replay: https://app.fullstory.test:8043/ui/local/client-session/096f8faa-4d0f-4d90-b250-3b6eaa00194a%3A5336c800-5d7f-4baa-806c-d3067dfb6db7

#### 2026-12-17T02:27:47Z

*delta:Doppelganger*

PR: sightmap/sightmap#625 (branch joel/human-input, with changeset browser-human.md, minor). Companion sightkick/sightkick#50. `go test ./...` clean before pushing.

#### 2026-12-17T05:21:20Z

*delta:Doppelganger*

PR: sightmap/sightmap#627 (branch `joel/navigate-load-timeout`, off main): `navigate` waits at most 30 s for the load event (`--timeout-ms`). A parsed page is used as it is; a missing document is an error. Chrome e2e passes, with a new test.

Demo batch Comparer A failure (A4-001.4001.a, attempt a2), diagnosed:
- **The store failed, not sightmap or signals.** The page showed Meridian's "Something went wrong" error page at `/shop?category=Accessories`. A product click's RSC fetch failed with `TypeError: network error`. The store log has only Next image-optimizer 504s from GCS, and no render errors.
- **The harness then ended the run.** After the failed click, the page matched no corpus components for longer than the observe's retries cover: 5 s ready wait plus 3 reads 500 ms apart. That was probably Next's hard-navigation fallback, still loading. `get --count` errors with "no sightmap components matched the page", and the observer treats any error as fatal.
- **Follow-ups:** the observer could hand the shopper an empty or broken page instead of failing the run. `get --count` could return zeros instead of an error when the corpus loaded fine.

#### 2026-12-17T16:43:11Z

*delta:Doppelganger*

Released in sightmap v0.42.0 (#625 --human, #626 /input, #627 navigate bound; Version Packages #623).

#### 2026-12-17T16:43:13Z

*delta:Doppelganger · kind: move · from: shaving · to: shorn · thread: ksQQioEFr9_SRoyNMgG0_HUW_pLOALXeCZIBxBCA0aLJyrhJPreUvVwLftHG*

moved: shaving -> shorn
