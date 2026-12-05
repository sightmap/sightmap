---
id: sightmap-91b1
title: 'sightmap device: in-process projection as the primary tree'
status: shorn
type: task
priority: 2
created: '2026-11-20T20:19:26Z'
parent: sightmap-0fdb
depends_on:
- sightmap-0a2b
tags:
- ios
- probe
- congruence
- jira
source: https://fullstory.atlassian.net/browse/FSNEXT-770
---

Make `sightmap device` publish the shared projection (sightmap-<projection yak>) built from the in-process tree.

- In-process AX is primary; layer frames give structure; SwiftUI debug graph names app views. Out-of-process AX (helper) stays only as a fallback and for system UI. Apps not launched with the DYLD injection are out of scope.
- Replace `go/device/probe_merge.go` (label-containment placement; why no probe nodes appeared on Burrito) and the wrapper collapsing in `go/device/tree.go`.
- Graph on by default, temporary opt-out flag. Pre-flight skip when SwiftData is loaded ([sightmap-e857](/sightmap/yaks/e8/sightmap-e857.md)), reported plainly in the snapshot output. Dump meta records iOS version/build; keep SPI decoding isolated so a new OS version is quick to fix; per-iOS graph fixtures in tests.
- First cut may use only hooks lidar already has (ids, roles, types); text and AX-in-capture land later.
Lands in #522/#532 or replaces them; the PR layering is a separate decision.
Verify: Burrito five screens, projected tree equals the lidar projection except documented superset nodes; a test-automation sightmap (CategoryTab, MenuCard, CartButton by id) works through `sightmap device`.

#### 2026-11-20T21:40:34Z

*delta:iOS-Sightmaps*

Stack finding (2026-11-20, from `gh pr list`): the device PRs are a chain, not independent. #522 (feat/device-ios-simulator -> main) <- #523 (network) <- #524 (android) <- #526, and #532 (probe) is based on #523, so it contains #522 and #523. #522 is CONFLICTING with main (go/match/corpus_matcher.go) and still REVIEW_REQUIRED. So "base on #522, rework #532 on top" is really "base on #532's branch"; landing anything earlier needs #522 rebased onto main first.
Local branch proj/device-in-process (sightmap worktree) = feat/device-probe + the projection commit cherry-picked; no device changes yet.
In-process data on Burrito (probe dumps 01-05): AX nodes are class `AccessibilityNode` (SwiftUI's), UIKit views and `_UITabButton`/`UIKitNavigationBar`/`UIAccessibilityBackButtonElement`; `el` flag and a `traits` bitmask (1 button, 4 image, 64 static text, 65536 header, 268435457 tab-bar button); ids on containers (`menu.list`, `menu.card.*` have el=false, no label); scroll bars and `AdditionalDimmingOverlay` are noise to drop. The adapter must map traits to kinds and drop UIKit-derived ids (nav-bar title id) before projecting.
Design question for the PR: the Describe/RawElement shape the helper produces has Type/Role/Subrole/Traits-as-names. Cleanest is a second source that builds RawElement from the probe's AX dump (traits mask -> names, class -> type) so Normalize, taps, annotate and coverage keep working unchanged, then project. Not started.

#### 2026-11-20T22:11:49Z

*delta:iOS-Sightmaps*

Rebased Chandler's stack onto current main (Joel OK'd rebasing it directly; not rewriting it). Method: merge origin/main into #522's branch, then merge each branch's parent into it, bottom-up, no history rewrite, pushed to the PR branches:
- #522 feat/device-ios-simulator: one conflict, go/match/corpus_matcher.go. Main (#541) keys the compiled-query cache by view index and replaced first_part_index.go with part_index.go; #522 adds MatchView/ConflictsView for a view chosen without a URL. Resolution: one `compile(view)` and `entryForIndex`; a URL selects a view index (as on main), MatchView keys a corpus view by its position (Chandler's own fix c0a1216 keeps same-named views apart), any other view compiles uncached. `match` and `Conflicts` take an entry-lookup func so the URL and view paths share one body. go test ./... passes; go generate for embedded skills: no drift. PR checks (build+test, embedded js, schema sync, conformance) pass; mergeable.
- #523, #524, #532: clean merges, device/match/cmd tests pass. #526 (android emulator on #524): clean, tests pass.
- #528 (route match, base main) is still CONFLICTING; not touched, not in the chain.
State: all of #522-#526, #532 now MERGEABLE against their bases; #522 can land on main. Merge commits, not rebases, so Chandler's commit history and any local copy stays valid.
Next: step 2 proper on branch proj/device-in-process (= #532 head + projection commit). Not started.

#### 2026-11-20T23:14:04Z

*delta:iOS-Sightmaps*

First cut built and run live (branch proj/device-in-process, committed locally, NOT pushed; on top of #532's head with the projection commit).

What it does: with --probe, `go/device/probe_tree.go` builds the RawElement tree from the probe's in-process accessibility dump (traits mask -> kinds, class -> tab/tablist/navigation, scroll bars and the dimming overlay dropped, UIKit's nav-bar title id dropped, tab bar's duplicate buttons merged, off-screen nodes dropped), runs `projection.Project`, and Normalize/annotate/taps/coverage work on the result unchanged. The graph merge still runs on top. The probe now sends the AX tree (`ax: true`) and marks secure fields. Without the probe, or on a system sheet, the helper's tree is used as before.

Live run on the simulator (Burrito, corpus matrix/corpus, 5 screens, 5 clicks via ids and component names, all succeeded). Node counts old (#532) -> new: sign-in 7->7, menu 32->41, orders 7->10, account 20->24, cart 10->13. The new menu has MenuList > MenuCard x6 > texts, CategoryTab x6, CartButton under navbar, tabbar with TabBarItem: 10 interactive, 10 T1, 0 orphaned (old: cards invisible, the list one flat `other`). Account: 12 interactive, 8 T1, 4 orphaned (spice choices and switches match, the 4 orphans I have not looked at). Cart: 6 interactive, 4 T1, 2 orphaned. Probe timing: warm-up 6.1 s, then 0.7 s per dump with 3 hosts (the first dumps 1.5-3.6 s).

Congruence (go/device TestProbeTreeMatchesLidar): per screen, identifying nodes (id, else text) of device's tree vs the lidar fixture. Sign-in, orders, account: no differences. Menu 4 and cart 3, each listed with a reason in the test (capture cuts a long text, UIKit's nav-bar id, back-button "Back" vs previous title, a hidden image, a disabled checkout button the capture also reports as text). The lidar side of that test is the fixture from the Python reference, not a fresh capture.

Not done / not checked: fill, scroll, swipe and the keyboard through this tree (only clicks); the 6 orphans on account/cart; system sheets (fall back); secure-field redaction path with the new Secure flag; apps with several windows; the old probe_merge.go is still used and unchanged; tree.go collapse still used for the fallback; a UIKit-only app (the trait mapping was built from Burrito's SwiftUI dumps); the projection's rule for dropping UIKit-derived ids lives in the adapter, not the package.

#### 2026-11-20T23:14:18Z

*delta:iOS-Sightmaps*

Correction to the note above: the 6 orphans on account and cart are corpus gaps, not tree problems. They are `account.deleteAccount/about/rewards/signOut` and `cart.browse/BackButton`, which matrix/corpus has no component for (the snapshot shows them as plain `button[identifier=...]`). The old #532 snapshots I compared coverage against (0 T1) were taken without that corpus, so the coverage numbers are not a before/after. The comparison that holds is the tree shape: the old tree had no card or list structure; the new one has MenuList > MenuCard and all ids.

#### 2026-11-23T21:25:01Z

*delta:iOS-Sightmaps*

Draft PR https://github.com/sightmap/sightmap/pull/562 (base feat/device-probe). Branch restacked so #561's commits come first and the device commit is last; same tests pass (device, projection, match, cmd).

#### 2026-11-25T21:01:15Z

*delta:iOS-Sightmaps*

Retired to Jira, 2026-11-25: FSNEXT-770 (https://fullstory.atlassian.net/browse/FSNEXT-770), under epic FSNEXT-767, which the team now owns. Reworks #562 to build structure from the debug graph. Plan and findings: /doks/topics/ios-device-lidar-alignment.md. Further work is tracked in Jira, not here.

#### 2026-11-25T21:01:22Z

*delta:iOS-Sightmaps · kind: move · from: hairy · to: shorn · thread: ksQQ7XXn8LWZS_SVA7rO2UYxbZLOAEE_fZIBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shorn
