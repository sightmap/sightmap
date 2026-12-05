---
id: sightmap-1add
title: 'Review: Sightmap + iOS'
status: shorn
type: task
priority: 3
created: '2026-11-03T14:33:50Z'
tags:
- review
- jira
source: https://fullstory.atlassian.net/browse/FSNEXT-767
---

Let's look over these changes and get it running locally so we can test everything carefully.
- https://github.com/sightmap/sightmap/pull/522
- https://github.com/sightmap/sightmap/pull/523
- https://github.com/sightmap/sightmap/pull/532

#### 2026-11-03T14:41:33Z

*delta:ksQQ7XXn8LWZS_SVA7rO2UYxbZLOAEE_fZIBxBCA*

Review prep: Joel's earlier evaluation of #522 and #523 against the Storefront SwiftUI app is now a wiki page, [iOS view trees, sightmap and Fullstory](https://github.com/cowpaths/joel/blob/yaks/doks/topics/ios-view-trees.md).

Use these as the review checklist (details and samples on the page):

- **#522, empty tab bar:** an out-of-process AX limit, not an iOS 26 limit. The in-process tree has all four tabs.
- **#522, socket path:** `device start` fails with a long `$TMPDIR` (`go/device/daemon.go:83`, 104-byte limit); no length check.
- **#522, fused labels:** no way to split a composite label; `selected` state is captured but not shown or extractable.
- **#523, `get-task-allow`:** without it `--network auto` falls back to the summary log; the first `/products` request showed only as a host-less entry.
- **Direction:** keep accessibility identifiers as the contract; the injected-probe route (B) is the open-source follow-up.

Test app and corpus: `code:projects/storefront/` (build per its README).

#### 2026-11-03T15:02:48Z

*delta-agent*

kind: move
from: hairy
to: shaving
thread: ksQQ7XXn8LWZS_SVA7rO2UYxbZLOAEE_fZIBxBCA0aLJyrhJPreUvVwLftHG
---

moved: hairy -> shaving

#### 2026-11-03T15:03:38Z

*delta-agent*

Checkpoint: stack built and exercised locally; code review not started.

- **Stack:** #522 base, #523 (network) on it, #532 (`--probe`) on #523. Also open, not looked at: #524 and #526 (Android). All three tips build and pass `go test ./...`.
- **Local refs** in the sightmap worktree: `pr-522`, `pr-523`, `pr-532`, built to `/tmp/sm/<n>/sightmap`. Storefront builds: `projects/storefront/build/DerivedData` and `DerivedData-gta`.
- **Findings** are in [Chandler's stack against these findings](https://github.com/cowpaths/joel/blob/yaks/doks/topics/ios-view-trees.md#chandlers-stack-against-these-findings). Short version: tabs, selected state and the socket path are fixed; `--probe` gives exact title, brand and price without `get-task-allow`; but the probe crashed the app on the product detail screen.

Next: read the diffs (start with `go/device/probe*.go` and `probe/probe.m`), retry the crash, and decide what to say to Chandler.

#### 2026-11-03T16:09:43Z

*delta-agent*

Code-review pass over #522, #523 and #532 done; findings are in [Code review of Chandler's stack](https://github.com/cowpaths/joel/blob/yaks/doks/topics/ios-view-trees.md#code-review-of-chandlers-stack).

- **Main finding:** `--probe` crashes Storefront deterministically on the product detail screen and the Favorites tab. The trap is inside SwiftUI's `_ViewDebug.Data.SerializedAttribute.encode`. Replacing the one `@Query` on the detail screen made the dump succeed, so SwiftData `@Query` is the likely trigger (not isolated on Favorites). Crash reports: `~/Library/Logs/DiagnosticReports/Storefront-*.ips`.
- **Passes:** `go test ./...` at all three tips; `TestE2E` at #532 on iOS 26.0 (192 s); run-log redaction checked with a real sign-in; the bot's findings all have fix commits.
- **Not reviewed:** Android (#524, #526), the Swift helper beyond checksum pinning, HAR reassembly, the SEP text.

Next: decide what goes to Chandler (crash first), and whether to post on the PRs.

[01-login](sightmap-1add/01-login.snap)

[02-shop](sightmap-1add/02-shop.snap)

[03-detail](sightmap-1add/03-detail.snap)

[04-cart](sightmap-1add/04-cart.snap)

[05-favorites](sightmap-1add/05-favorites.snap)

[06-account](sightmap-1add/06-account.snap)

[01-login.snap.tree](sightmap-1add/01-login.snap.tree.json)

[02-shop.snap.tree](sightmap-1add/02-shop.snap.tree.json)

[03-detail.snap.tree](sightmap-1add/03-detail.snap.tree.json)

[04-cart.snap.tree](sightmap-1add/04-cart.snap.tree.json)

[05-favorites.snap.tree](sightmap-1add/05-favorites.snap.tree.json)

[06-account.snap.tree](sightmap-1add/06-account.snap.tree.json)

![06-account](sightmap-1add/06-account.png)

#### 2026-11-03T17:54:59Z

*delta-agent*

Baseline snapshots captured at #522 (`9843c66`, plain accessibility reader, no probe) against Storefront on the iPhone 17 Pro, iOS 26.2, with the `shop.yaml` corpus: login, shop, product detail, cart, favorites, account. Each is a `.snap` (the text view) plus `.snap.tree.json` (the normalized `ComponentNode` tree that `sightmap explain --snap` and `sightmap coverage` read), attached to this yak. Taken in one session without `--probe`, so they are what a probe or another reader would be compared against.

What the tree holds per node: `role`, `name`, `text`, `value`, `state` (`disabled`, `selected`), `element` (`tag`, `id`, `attrs.identifier`, `attrs.text`), `bounds`, `isVisible`, `isInteractive`, `inViewport`, `isIgnored`, `nthChild`, `children`.

Probe-crash work is on the child yak [sightmap-e857](/sightmap/yaks/e8/sightmap-e857.md): minimal repro found (a `@Query` inside a `NavigationStack` or `TabView`), and in-process recovery ruled out.

#### 2026-11-03T18:52:34Z

*delta-agent*

Comparing the session-review capture of Storefront against `sightmap device` snapshots: **partly done, blocked on the tree.**

Setup: one session driven through `sightmap device` at #522 on the iPhone 17 Pro, six screens (login, shop, product detail, cart, favorites, account), with the `.snap` and `.snap.tree.json` taken at each step. Opened with `subtext review open` against the local stack (CLI, not MCP). Done three times; the third has the same shape as the others.

**What the capture has.** The click events carry the recorded element selector, and these line up with the device tree where there is an identifier:

| Step | Recorded by Fullstory | `sightmap device` reports |
|---|---|---|
| back button | `_uibuttonbarbutton#BackButton` | `button[identifier="BackButton"] "Shop"` |
| Cart tab | `_uitabbutton#cart "Cart"` | `tab[identifier="cart"] "Cart"` |
| Favorites tab | `_uitabbutton#heart "Favorites"` | `tab[identifier="heart"] "Favorites"` |
| Account tab | `_uitabbutton#person.crop.circle "Account"` | `tab[identifier="person.crop.circle"] "Account"` |
| tap on a product row | `swiftui "Search^products^Shop^Favorites^Cart^Account"` | `button[identifier="shop.product.2"] "Eyeshadow Palette with Mirror, Glamour Beauty, $19.99"` |

So UIKit-backed controls (tabs, the navigation back button) match on id and label, and the SwiftUI row does not: it is recorded as an anonymous `swiftui` element whose label is the surrounding screen's text, not the row's. This is the gap the wiki page already describes, now seen in the click stream.

**What does not work.** `subtext review snapshot` returns only its `Rendered:` header for every timestamp and every `include`/`lens` combination, in sessions opened right after capture and after waiting, with and without uploading the corpus (`subtext sightmap upload` answers `{"components":3,"ok":true}`). The same call returned a tree for the Oct 30 session in the earlier README, so something on the stack changed or is down. `https://st.fullstory.test:8043/subtext/health` returns 500; `api` returns 404 and `mr` 302, which I cannot tell apart from normal. I did not look inside the stack. Without the recorded tree there is no node set to diff.

Next: find out whether the snapshot service on the local stack is up. Then diff node set, roles and names for the six screens.

Files: the device snapshots are in `/tmp/sm/snaps3/` (also attached earlier, from the baseline run).

[ios-compare](sightmap-1add/ios-compare.tgz)

#### 2026-11-03T21:26:18Z

*delta:iOS Sightmaps*

**Correction to my last note:** `review snapshot` does return a tree. I had been calling it with `--include`/`--lens` in JSON mode, where the CLI printed only the `Rendered:` header. With **`--format text`** (the form the Oct 30 README used) the full tree comes back. The local stack was fine; the mistake was mine.

## Comparison: Fullstory's recorded tree vs `sightmap device`

One session of Storefront (iPhone 17 Pro, iOS 26.2, #522 without the probe), six screens, a `sightmap device snapshot` and a `review snapshot --format text --lens full` at the same moment of each. The attached `ios-compare.tgz` holds both trees per screen, `compare.py` and its `report.txt`. Matching is by identifier and by displayed text; role is compared where it can be.

| Screen | Fullstory nodes | Device nodes | Device identifiers found in Fullstory | Device names found in Fullstory |
|---|---|---|---|---|
| login | 89 | 7 | 0 of 3 | 2 of 5 |
| shop | 227 | 41 | 4 of 37 | 5 of 40 |
| product detail | 177 | 22 | 6 of 12 | 7 of 21 |
| cart | 101 | 10 | 4 of 5 | 5 of 10 |
| favorites | 98 | 9 | 4 of 4 | 5 of 9 |
| account | 174 | 17 | 4 of 9 | 5 of 17 |

They do not match: the two trees are different shapes, not the same tree with differences.

**What matches** is exactly what UIKit owns:

- The tab bar: four `_uitabbutton#bag|heart|cart|person.crop.circle` with labels Shop, Favorites, Cart, Account, against the device's four `tab[identifier=…]`.
- The navigation bar: its title (`Shop`, `Cart`, `Favorites`, `Account`, and `Eyeshadow Palette with Mirror` on the detail screen) and `BackButton`.
- `detail.favorite` on the detail screen.
- The search field label, `Search products`.

**What is missing from Fullstory**, on every screen, is SwiftUI's content:

- Every identifier on a SwiftUI control: all 25 `shop.category.*` chips, all 7 `shop.product.*` rows, `login.username`/`password`/`submit`, `detail.addToCart`/`quantity-*`/`reviews`/`gallery`, `cart.checkout`, `account.*`.
- All the text those controls show (prices, brand, description, "Your Cart Is Empty", "No Favorites", "Sign Out", "Version, 1.0 (1)"), none of which appears in Fullstory's tree.
- The login screen has Fullstory seeing a `uitextfield` with its text (`em`, then a masked `********`), where the device tree names the field `login.username` and `login.password`.

**What is only in Fullstory:** 89 to 227 nodes of plumbing per screen (hosting views, `swiftui` layers, `uikit._…` internals, list-cell content views, the keyboard window), against 7 to 41 on the device side. The device tree's node set is a small subset of Fullstory's, and Fullstory's has nothing under the SwiftUI layers.

**Roles differ in vocabulary:** Fullstory uses `list`, `navigation`, `tablist`, `textbox`, `img`, `button`, `group`, `swiftui`; the device tree uses `application`, `heading`, `text`, `button`, `tab`, `textfield`, `securetextfield`, `switch`, `popup`, `cell`, `other`. A `tab` is a `button` in Fullstory's tree.

So this is the gap the wiki page predicted (C1 through C3 under "Decision tree"), measured: plain accessibility-only selectors work for UIKit-backed controls and match nothing for pure-SwiftUI ones. Nothing in the three PRs changes that; the probe adds structure to the device side only.

**Open:** whether you want to compare `--probe` output too (it crashes on three of these six screens: detail, favorites and account have hosts that trap, so only login, shop and cart would be comparable), and what "match" should mean for the plumbing nodes.

#### 2026-11-03T21:26:36Z

*delta:iOS Sightmaps*

Correction to the note above: it says the probe crashes on detail, favorites and account. I reproduced the crash on the product detail screen and on the Favorites tab only. I did not run the probe on the account screen, or on login or cart, so which of the six screens a `--probe` comparison could cover is untested.

#### 2026-11-03T22:15:33Z

*delta:iOS Sightmaps*

Checked the stack against our earlier notes (written into [What the stack took from these notes](https://github.com/cowpaths/joel/blob/yaks/doks/topics/ios-view-trees.md#what-the-stack-took-from-these-notes)).

- **Same heads as we tested:** #522 `9843c66`, #523 `4617fbb`, #532 `73809b6`, all last pushed Nov 2; nothing newer on Chandler's branches. Not tested: Android (#524, #526). #528 (page-name routes) is a separate PR, not in the stack.
- **Fullstory:** the stack never touches it, by design (#522: "no dependency on any analytics or session-replay SDK"). Storefront's instrumentation (`FS.page`, `fsUnmask`, `fsExclude`, `identify`) is unused by `sightmap device`, and the app has no `fsSetAttribute` hooks.
- **SwiftUI nodes:** only with `--probe`, and only for list-row-style content (title, subtitle, price on Shop rows). None of it comes by default.
- **Our options:** A's gaps and B are in; C1 to C3 and the validation API are not.

The comparison against Fullstory's recorded tree (previous note) used #522 without the probe, so it does not yet measure what `--probe` changes.

#### 2026-11-03T22:43:20Z

*delta-agent*

Read Chandler's two Indent threads (iOS Research, the coordinator, and Local iOS Research, the working session) through the Indent GraphQL API with Joel's stored login, read-only. Summary and the path he took are in [How the iOS and Android sightmap device PRs came about](https://github.com/cowpaths/joel/blob/yaks/doks/topics/chandler-ios-sightmap-path.md).

Points that matter for the review:

- He took our view-trees README as the brief and had agents work through it phase by phase. Most of the code was written and pushed by sub-agents between his messages; his own turns are short approvals.
- He adopted our option A fixes, option B (the probe, #532) and accessibility identifiers as the contract. C1 is only a local mn prototype, pending four decisions addressed to Joel; C2 and C3 are not pursued.
- #532 calls the SwiftUI serializer crash "seen once". We reproduced it deterministically ([sightmap-e857](/sightmap/yaks/e8/sightmap-e857.md)), which he should hear.
- Unresolved on his side: SEP-0021's selector profile rejects the escaped ids #522 now writes (a question to Clint on #493, unanswered since Nov 2); no PR has an approval.

#### 2026-11-04T00:48:47Z

*delta-agent*

Read the SDK's own SwiftUI mechanism and Chandler's C1 prototype against our notes (findings in [The SDK's own SwiftUI mechanism](https://github.com/cowpaths/joel/blob/yaks/doks/topics/ios-view-trees.md#the-sdks-own-swiftui-mechanism-and-where-the-three-meet)).

- **Maciej's point, precisely:** the SDK does not read SwiftUI's view graph. It rewrites the customer's source (`FullStorySwiftUIWrapper`, pre-build) so `Text` becomes `__FsSText`, `.accessibilityIdentifier` becomes `.__FsSaccessibilityIdentifier`, and each view struct is tagged with its name; every proxy hides its tag in a `.shadow(radius:x:)` value that the scanner decodes. That records type names and the Text string as it appears on screen.
- **Storefront does not use it.** No transform build phase, no `FSSwiftUISelectors`, selector version 2. So the session we compared had none of this. Turning V4 on is the missing fourth column.
- **Chandler's C1** is now draft #115222 (it was local-only in the earlier summary): it walks accessibility nodes and attaches identifiers to layers by frame, and needs a private per-host switch to turn accessibility on.
- **Overlap with #532:** type names and Text values, from opposite ends (compile time on device, runtime in the simulator). Unverified: tag naming (`Module.Type` vs `Type`), and whether the transform's `id` attribute becomes `#id`.

[ios-congruence](sightmap-1add/ios-congruence.tgz)

#### 2026-11-04T22:30:27Z

*delta:iOS Sightmaps*

Congruence test (full write-up: [How congruent are the trees?](https://github.com/cowpaths/joel/blob/yaks/doks/topics/ios-view-trees.md#how-congruent-are-the-trees); data and scripts: `ios-congruence.tgz`, attached).

**Heads-up on the farm:** the wiki was renamed to `doks/` by Joel's commit `775a06f` (15:02 today) and `yaks` is now 0.0.32 with `yaks dok …` in place of `yaks page …`. My earlier notes link `/wiki/...`; those links are now stale. I did not rewrite them.

Result, on the six Storefront screens (no SDK transform, no SwiftUI graph call):

- Fullstory's recorded tree **is** the CALayer tree minus some layers: its node ids are the layers' addresses (98 to 99% on four screens), tags and parents agree exactly where they join, and about a quarter to a third of layers are omitted.
- Every out-of-process accessibility element has a layer at its exact frame (47 of 48), but the layer is anonymous (`swiftui`); only UIKit-backed controls carry the identifier.
- The out-of-process accessibility tree is a subset of the in-process one up to the root node and two container labels.
- The SwiftUI graph is a different tree; with it, only shop got `view`/`text` nodes, cart and account got none, favorites and detail crash.

Two runs joined worse (login 79%, cart 65%); not diagnosed.

#### 2026-11-04T23:03:30Z

*delta:ksQQ7XXn8LWZS_SVA7rO2UYxbZLOAERQaZIBxBCA*

Saved Maciej's SelectorLab report (a Compose app, `sightmap device` on a Pixel 9a against the Subtext tree, SDK auto-selectors on and off) as source `sources/2026-11-04-78596805`, and wrote [Android and Compose](https://github.com/cowpaths/joel/blob/yaks/doks/topics/android-compose-selectors.md): what we checked, what it adds to the iOS picture, and what it suggests.

- **Checked:** the "drops `heading()` and `stateDescription`" claim is not a drop in #526. The reader parses `uiautomator dump`, whose per-node attributes are fixed and do not include them. A different reader would be needed.
- **Checked:** the `testTagsAsResourceId` limit is documented in #526 and the snapshot says so.
- **Same on iOS:** one page per session in the review map, and `lens=visible` / `interactive` returning no selectors, ids or labels.
- **Not checked:** every Fullstory column and the SDK/Subtext issues, and SelectorLab itself.
- **Suggestion:** run Maciej's matrix on iOS with a small fixture app (V2 and V4), which would answer the with and without SDK question directly.

#### 2026-11-16T17:58:33Z

*delta:iOS Sightmaps*

Catch-up after the Slack summary (Nov 15). Split into what I checked against GitHub and the repos today, and what is only in the summary.

## Checked today

- **sightmap stack:** #522 `9843c66`, #523 `4617fbb`, #524 `f63063c` and #532 `73809b6` are the same heads we built and tested. Nothing new on the iOS stack since Nov 2. Changed: #526 (Android emulator, Nov 4) and #528 (page-name routes): it now roots slashless names and **stays case-sensitive**, with a `route-not-rooted` error for routes that don't start with `/`. Draft SEP-0027 describes it.
- **sightmap `main`** has moved a lot (about 20 PRs since Nov 3, almost all browser-side, from Joel and Clint). None touch `go/device`, which is still only on the PR branches.
- **mn:** #114336 "iOS: SwiftUI Automatic Pages" **merged Nov 12**. It is opt-in (`EnableSwiftUIAutomaticPages`), names SwiftUI screens from `FSScreen`, SwiftUI selector tags on layers and the hosted view type, and appends a tab position (`MyApp.HomeTab[0]`) unless the app sets `FSScreen.fullstoryScreenName`. #115174 and #115175 (the two SDK bug fixes) have changes requested since Nov 12. #115222 (C1 prototype) is still draft, last touched Nov 5, and its branch has had no commit since Nov 3.
- **potemkin `native/`:** Burrito apps for iOS (UIKit and SwiftUI), Android (Views, Compose) and React Native, with no analytics code, a mock server, seven Maestro flows and a spec of stable dotted ids (`menu.list`, `cart.line.<itemId>`, `signin.submit`...). None has a `.sightmap/` yet (the web `village/burrito` does). Built with Xcode 26.6 per its README; this Mac has Xcode 26.2, so the iOS apps are not built here yet.

## Only in the Slack summary (not verified here)

subtext#38 and #40, the SelectorLab results, the lidar findings, the root-alpha fix, and Maciej's plan to run SampleApp both ways. None of those repos or captures is in our worktrees.

## How it lines up with our findings

- **Same shape on Android Compose as on iOS:** the OS tree has state and clean merged labels, Fullstory has identifiers and attributes the OS tree never will, and the join keys that work are identifier, label and test tag.
- **One real difference:** on Android Compose a `testTag` on a Button shows on both sides. On iOS V2 a SwiftUI `accessibilityIdentifier` does not reach Fullstory at all (our Shop comparison: 0 of 25 chips and 0 of 7 rows). C1 (#115222) is the iOS analogue and is not merged.
- **Maciej's "the iOS SDK already reads SwiftUI view structure":** I read that as the V3/V4 source transform (our earlier section), not as reading SwiftUI's view graph. Worth confirming with him.
- **Screen identity:** Automatic Pages is the first real answer to the "what is a URL on iOS" question in the iOS proposal, and it names screens by type and tab position, not by the names Storefront sends with `FS.page`.

Open: Maciej's FS capture of the same SampleApp screens would give us the V3/V4 column without us instrumenting Storefront.

[burrito-trees](sightmap-1add/burrito-trees.md)

[burrito-trees-captures](sightmap-1add/burrito-trees-captures.tgz)

#### 2026-11-25T21:01:20Z

*delta:iOS-Sightmaps*

Retired to Jira, 2026-11-25: FSNEXT-767 (https://fullstory.atlassian.net/browse/FSNEXT-767), under epic FSNEXT-767, which the team now owns. The review of Chandler's stack continues as FSNEXT-768 (#522, #523, #532, #524, #526). Plan and findings: /doks/topics/ios-device-lidar-alignment.md. Further work is tracked in Jira, not here.

#### 2026-11-25T21:01:27Z

*delta:iOS-Sightmaps · kind: move · from: shaving · to: shorn · thread: ksQQ7XXn8LWZS_SVA7rO2UYxbZLOAEE_fZIBxBCA0aLJyrhJPreUvVwLftHG*

moved: shaving -> shorn
