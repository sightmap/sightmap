---
id: sightmap-e857
title: 'Probe (--probe, #532) crashes the app on SwiftData @Query screens'
status: shorn
type: bug
priority: 2
created: '2026-11-03T17:41:46Z'
parent: sightmap-1add
tags:
- ios
- probe
- jira
source: https://fullstory.atlassian.net/browse/FSNEXT-769
---

Found while reviewing the iOS stack ([sightmap-1add](/sightmap/yaks/1a/sightmap-1add.md)). `sightmap device start --probe` takes Storefront down every time it reads the product detail screen or the Favorites tab: SwiftUI traps in `_ViewDebug.Data.SerializedAttribute.encode` (`JSONEncoder.unkeyedContainer()`), inside the probe's `makeViewDebugData` call.

Findings so far are in [the wiki page](https://github.com/cowpaths/joel/blob/yaks/doks/topics/ios-view-trees.md#the-probe-crash). Goal: find the exact trigger, and decide what the probe (or the PR's docs) should do about it. Experiments run on a local branch of the sightmap worktree and in throwaway copies of Storefront; nothing is pushed.

#### 2026-11-03T17:41:47Z

*delta-agent*

kind: move
from: hairy
to: shaving
thread: ksQQ7XXn8LWZS_SVA7rO2UYxbZLOAEE_fZIBxBCA0aLJyrhJPreUvVwLftHG
---

moved: hairy -> shaving

#### 2026-11-03T17:51:02Z

*delta-agent*

Minimal repro found, with a throwaway app (`/tmp/qrepro`, a one-file SwiftUI + SwiftData app whose screen is picked by a `VARIANT` env var) and a raw probe client that dumps over the probe's socket (so sightmap's own merge and exclusion logic is out of the picture).

**Crashes** (the app dies during `makeViewDebugData`):

- `NavigationStack { view with @Query }`, for a plain `@Query`, a sorted one, or a filtered one
- `TabView { ... @Query ... }`
- every `SWIFTUI_VIEW_DEBUG` mask tried (1, 2, 4, 8, 16, 32, 64): the mask does not matter

**Does not crash:**

- the same `@Query` view with no `NavigationStack` or `TabView` around it
- a `NavigationStack` around a plain view, `@Environment(\.modelContext)`, a `@Model` in `@State`, an `@Observable` environment object, or a `@State` array of models
- an on-disk store, empty or seeded, makes no difference

So the trigger is a `@Query` property inside a navigation or tab host. The trap is `JSONEncoder.unkeyedContainer()` inside SwiftUI's own `SerializedAttribute.encode(to:)`, which looks like a Codable value encoding twice at one path; that is inside SwiftUI and the app cannot work around it.

Next: whether the probe can survive it (crash isolation), since it cannot know in advance which hosts will trap.

[Repro](sightmap-e857/Repro.swift)

[pdump](sightmap-e857/pdump.py)

#### 2026-11-03T17:53:38Z

*delta-agent*

Tried to make the probe survive the trap, and it cannot be done safely from inside the app.

**Experiment** (a patched copy of `probe.m`, not the PR's file): install `SIGTRAP`/`SIGILL` handlers, wrap each `makeViewDebugData` call in `sigsetjmp`, and `siglongjmp` back out of the trap.

- The trap is caught and the dump returns; the app stays alive, and an immediate second dump of the same screen is caught the same way.
- Skipping the remaining hosts after the first trap (a second variant) kept the app alive across two more dumps.
- **But it corrupts SwiftUI.** After a recovered trap, driving the app through tabs for a few seconds crashed it with `SIGSEGV` in `swift_beginAccess` → `swift::runtime::AccessSet::insert`, called from `EnvironmentValues.init()`, during ordinary layout. Jumping out of Swift code skips the unwind that ends its exclusivity-access tracking, so the access set is left holding a stale entry.

So in-process recovery is not an option; a trap in the serializer has to be avoided, not survived.

**What is left, with the facts so far:**

1. **Keep crash-and-learn** (the PR's design): the first read of an affected screen kills the app once per host class; relaunch continues without it. The cost is a dead app in the middle of a test run.
2. **Narrow what is dumped.** The row-level `CellHostingView`s dumped fine in every run, including in the same app where the navigation and tab hosts crash. A default that reads only those, plus any host that has not crashed, would give list rows their `view` and `text` nodes without risking the root, tab and navigation hosts. Screens whose content lives in the navigation host (the detail screen) would get nothing. Not tried.
3. **Say so**, in the docs and in `--probe` output, that apps using SwiftData `@Query` inside a `NavigationStack` or `TabView` can take the app down on first read.
4. **Report it upstream to Apple** with the repro; the bug is in `_ViewDebug.Data.SerializedAttribute.encode(to:)`.

Attached: `Repro.swift` (the one-file repro app; build as any iOS app target, launch with `VARIANT=nav-query`) and `pdump.py` (a raw probe client). The crash needs the probe's `DYLD_INSERT_LIBRARIES` + `SWIFTUI_VIEW_DEBUG` launch, as in `go/device/probe.go`'s `ProbeLaunchEnv`.

#### 2026-11-03T18:52:33Z

*delta-agent*

Crash reports, kept here as asked (not copied anywhere else).

- 21 `Storefront-*.ips` files in `~/Library/Logs/DiagnosticReports/`, all dated 2026-11-03, from this session's probe experiments. Nothing was deleted or moved.
- **`105604` to `105724` (4 files):** the original reproduction, probe on the product detail screen, then the same with `SWIFTUI_VIEW_DEBUG` masks 1, 3 and 27. All `EXC_BREAKPOINT` / `SIGTRAP`, 70 frames, trapping in `__JSONEncoder.unkeyedContainer()` under `_ViewDebug.Data.SerializedAttribute.encode(to:)`, reached from `-[_UIHostingView makeViewDebugData]` called by `sightmap-probe.dylib`'s `dump`.
- **`124802` to `125018` (about 14 files):** the minimal-repro matrix (a `@Query` inside a `NavigationStack` or `TabView`, then the mask sweep). Same trap.
- **`125133`:** the first recovery experiment (signal handler plus `siglongjmp`). `EXC_BAD_ACCESS` / `SIGSEGV` in `swift::runtime::AccessSet::insert` via `swift_beginAccess` inside `SerializedAttribute.encode`, so the recovered state was already bad.
- **`125252`:** the second recovery experiment, a few seconds after a recovered trap: `SIGSEGV` in `swift_beginAccess` from `EnvironmentValues.init()` during ordinary layout.
- `100102` predates the probe work and was not examined.

To list them: `ls ~/Library/Logs/DiagnosticReports/Storefront-2026-11-03-*.ips`. Each is a JSON document after its first line.

#### 2026-11-25T21:01:14Z

*delta:iOS-Sightmaps*

Retired to Jira, 2026-11-25: FSNEXT-769 (https://fullstory.atlassian.net/browse/FSNEXT-769), under epic FSNEXT-767, which the team now owns. Cause and repro stay here (Repro.swift, pdump.py); the fix is the Mirror walk in FSNEXT-769. Plan and findings: /doks/topics/ios-device-lidar-alignment.md. Further work is tracked in Jira, not here.

#### 2026-11-25T21:01:25Z

*delta:iOS-Sightmaps · kind: move · from: shaving · to: shorn · thread: ksQQ7XXn8LWZS_SVA7rO2UYxbZLOAEE_fZIBxBCA0aLJyrhJPreUvVwLftHG*

moved: shaving -> shorn
