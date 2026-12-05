---
id: sightmap-423b
title: Optional Fullstory instrumentation for potemkin native apps; FS check on Burrito
status: shorn
type: task
priority: 2
created: '2026-11-16T22:16:40Z'
parent: sightmap-1add
tags:
- ios
- probe
---

Goal (Joel, Nov 16): get a real Fullstory capture of the FS-free Burrito app without forking it, then compare what FS records with what `sightmap device` reports, using lidar's mobile component code (`components_mobile.go`) as the guide for why FS components are the way they are. Capture to the local stack so local lidar changes can be tried; component-generation decisions there are not settled, so changes for sanity and congruence are on the table.

Scope for now: Burrito (iOS SwiftUI) only. More complex patterns and other frameworks later. The instrumentation should be optional (a script or overlay), so `native/` apps keep passing `check-no-fullstory.sh`.

#### 2026-11-16T22:16:42Z

*delta:iOS Sightmaps · kind: move · from: hairy · to: shaving · thread: ksQQ7XXn8LWZS_SVA7rO2UYxbZLOAEE_fZIBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

[ios-burrito-fs](sightmap-423b/ios-burrito-fs.tgz)

#### 2026-11-16T22:32:12Z

*delta:iOS Sightmaps*

Burrito now has an optional Fullstory capture path, and a first comparison. Scripts, dumps and Fullstory's recorded trees are attached (`ios-burrito-fs.tgz`). Everything ran under `~/work-scratch/ios`; Burrito's source and project are untouched, so `check-no-fullstory.sh` still passes.

## The optional instrumentation

No source, project or package change. A script takes the **built** `.app` and makes an instrumented copy:

1. `fs-instrument-ios.sh IN.app OUT.app` adds the `FullStory` dict to the copy's `Info.plist` (org `local`, host `fullstory.test:8043`, SwiftUI on, selector version 2), embeds the SDK's `FullStory.framework` (simulator slice, downloaded from the release zip the Swift package points at), runs `FullStoryCommandLine` over the copy, and re-signs ad hoc.
2. `fs-launch-ios.sh` installs the copy and launches it with `SIMCTL_CHILD_DYLD_INSERT_LIBRARIES` pointing at that framework. The SDK starts itself (it starts a session on `UIApplicationDidBecomeActive`), so the app needs no `import FullStory` and no start call.

Without `FullStoryCommandLine` the SDK logs "Unable to read FullStory.json" and does not record.

## First comparison (SDK 1.76.0, selector V2, no source transform)

Five Burrito screens, taken at the same moment as a `sightmap device` snapshot and the probe's layer dump (the layer-address patch from the join prototype).

**Fullstory's tree is again the layer tree, minus some layers.** 96 to 98% of FS node ids are a probe layer's address, tags and parents agree exactly where they join, and Fullstory omits 62 to 72% of layers on these screens (more than the 20 to 40% we saw on Storefront; Burrito's List rows have more internal layers).

**Identifiers and text do not reach Fullstory for SwiftUI controls**, same as Storefront:

| Screen | device ids | present in FS selector | device text nodes | device text visible in FS |
|---|---|---|---|---|
| sign-in | 4 | 0 | 4 | 0 |
| menu | 11 | 4 | 34 | 4 |
| orders | 4 | 3 | 6 | 5 |
| account | 15 | 3 | 20 | 5 |
| cart | 7 | 4 | 9 | 4 |
| total | 41 | 14 | 73 | 18 |

The identifiers that do arrive are all UIKit-backed: the three tabs and `menu.cart` (a navigation bar button). None of the `signin.*`, `menu.tab.*`, `menu.list`, `account.*` or `cart.*` ids does. Text that arrives is the tab labels and navigation titles; the menu items' names, descriptions and prices do not.

**Privacy masking is on by default**, and it matters here: most of the FS nodes under SwiftUI are `masked` (39 of 51 on sign-in, 87 of 99 on menu). The sign-in fields are masked and one is `excluded`. Whatever else the SDK does, its default recording hides SwiftUI text, so "text arrives" needs the app to unmask (`.fsUnmask()` as Storefront does), which Burrito does not.

## One thing to know before trusting the timing

`review snapshot` at the moment I wanted often returned the **previous** screen: at 5800 ms it is the sign-in screen, at 5900 ms the menu, although I had taken the device snapshot of the sign-in screen at 5800 ms. The timestamps I took the device snapshots at are not the SDK's frame times, and Fullstory frames lag the screen by about a second. I picked each screen's Fullstory tree by scanning timestamps and checking its content (`timestamp-scan/`), not by time alone. The comparison above uses those, and the sign-in row is the one most affected: its first tree is a keyboard-window frame (11 nodes).

## What this says about lidar's tree

In `components_mobile.go` (master): the role comes from the view class name (`classifyViewClass`), so a layer with tag `swiftui` gets the role `swiftui`, `_uicollectionviewlistcellcontentview` becomes `listitem`, `_uitabbutton` becomes `button`. A view whose class maps to nothing is a **wrapper** and is collapsed when it has one child (`wrapperKind`, `comptree.go`). That is why Fullstory's component tree has so little under a SwiftUI host, and why a row shows only as a list cell with `swiftui` layers under it. Identifiers come from the SDK-recorded `id`; SwiftUI controls have none.

Not done: V4 (source transform) on Burrito, lidar's own component output on these sessions, Burrito UIKit.

#### 2026-11-17T21:36:37Z

*delta:iOS Sightmaps*

V4 / lidar / SDK investigation, Burrito iOS (SwiftUI), everything unmasked.

How a value gets from the app to the snapshot (traced and checked on the device):
1. The V4 wrapper rewrites Text/VStack/.accessibilityIdentifier into proxies. Each proxy tags its CALayer through the shadow: radius -> FSViewProperties (method / id attributes) or a type name; x-offset -> Text value. Decoded in the simulator with a probe (native/scripts/ios-fs/probe-layers.m): 330 of 525 menu layers are tagged, 14 carry an id, 33 carry real text.
2. The SDK scanner reads the radius into the selector (tag, id, className) per view. It reads the x-offset text only for tap events (FSEventTracker). The per-view viewText path skips layers whose delegate is _SwiftUILayerDelegate (FSWindowScanner.mm ~4114, FSDisplayScanner.mm ~1075), so SwiftUI Text never reached viewText.
3. lidar viewtree parses id into the selector. comptree.convert collapses single-child wrapper chains; an id did not stop that, so id-tagged nodes were dropped from the snapshot, not by the SDK.

Local experiments (mn branch joel/ios-sightmaps, uncommitted, marked EXPERIMENT):
- comptree.go: a SwiftUI node with a selector id counts as a named element (no collapse). Unscoped it changed 80 goldens (Android, old iOS); scoped to tag swiftui it changes none, comps tests pass.
- FSWindowScanner.mm / FSEventTracker.{h,mm}: for _SwiftUILayerDelegate layers, record the shadow-encoded text as viewText. SDK built from source (xcodebuild, Debug, simulator arm64).

Results on Burrito, FS snapshot vs device tree (5 screens):
- before (stock 1.76.2 SDK, V4 wrapper, no lidar change): ids 0 of the 14 SwiftUI ids; text about 6 of 29.
- lidar change only: all 14 SwiftUI ids reach FS.
- lidar change + SDK text patch: ids 14 of 14 (plus the 4 UIKit-backed tab/nav ids); device text 61 of 63 (misses: truncated description, a clipped tab).
- FS types them as swiftui/modifiedcontent/hstack/text, not button/list. Text nodes get role text. Buttons come from the UIKit-style class name.

Still open / not fixed:
- The wrapper rewrites .accessibilityIdentifier to set only FS's id and drops SwiftUI's own identifier, so the device (accessibility) tree loses every Burrito identifier on the wrapped build (sightmap device click menu.cart no longer works; it is "cart" via the UIKit bar button).
- Toggle inside LabeledSwitch: the id layers account.switch.* wrap a UISwitch subtree; they did not appear in FS (investigate).
- Selector type tags are still names like ModifiedContent, not roles; role mapping lives in lidar classifyViewClass.
- Used master selectors only for the wrapper build; Burrito was built against an older selectors package.
- Stock-SDK numbers above come from selector version 4 with SwiftUISelectorPreview 1; V2 numbers are in the earlier notes.

Scripts moved to potemkin native/scripts/ios-fs (README there). Data attached.

[ios-v4-fs](sightmap-423b/ios-v4-fs.tgz)

[burrito-congruence](sightmap-423b/burrito-congruence.txt)

#### 2026-11-17T23:48:31Z

*delta:iOS Sightmaps*

Congruence summary on Burrito (wrapped V4, all patches), attached burrito-congruence.txt (per identifier):
- ids: 41/41 on both trees (device accessibility tree and FS snapshot).
- Roles differ in a regular way. The FS node that carries the app's id is a bare swiftui wrapper (no role); the real role sits one to three nodes below it (button, list, switch, link, textbox, text). The device tree has the role ON the id node. Text mostly sits on the id node in FS (text, switch labels) but button labels often sit on the descendant.
- Selected tab: the UIKit tab id of the currently selected tab is ABSENT from FS on every screen (tab.menu on menu, tab.orders on orders, ...). Matches the SDK skipping UIKit SelectedContentView layers (FSWindowScanner.mm, skipBecauseInvisible). Unselected tabs arrive. This is an SDK gap, not lidar.
- Tab ids in FS are partly image names (fork.knife, ...) as before.
- Not covered: masking, UIKit Burrito, nested ids, ScrollView of buttons, other frameworks.

#### 2026-11-18T01:36:34Z

*delta:iOS Sightmaps*

CORRECTION to the congruence note above: "the selected tab's UIKit id is ABSENT from FS on every screen" is wrong. The FS snapshot has all three tab ids (`_uitabbutton#tab.menu|orders|account`) on every screen, with the selected one marked `selected`. The finding came from my table's parser, whose regex did not allow the `selected` marker after the label, so it dropped exactly the selected tab's node. I re-ran it with the marker allowed and checked the raw snapshots (dumps-v4id2/scan/*.final.txt, matrix/D-v4-fs/scan/f*.txt) by hand. So: no SDK gap here, and the "selected-tab omission" item is removed from the open list. The attached burrito-congruence.txt is replaced with the corrected table (it now carries a correction line at the top).
Lesson kept: derive these tables from the raw trees and spot-check one entry per class by eye before writing a finding.

[burrito-congruence](sightmap-423b/burrito-congruence.txt)

#### 2026-11-18T22:49:28Z

*delta:iOS Sightmaps*

Revisiting "can `device` only see the a11y tree?" (Joel's question, after the burrito-trees report).

Answer: no, and it is already documented. doks/topics/ios-view-trees.md ("The four trees", "Ways to read the trees from the simulator", "How congruent are the trees?") shows that code injected with DYLD_INSERT_LIBRARIES sees the CALayer tree (what FS records), the UIView tree, the in-process a11y tree and SwiftUI's debug graph, with no SDK and no source change. #532's probe is that injected dylib. The dok's congruence measurement: FS node ids are layer addresses (98-99%); every recorded tag is explained by the layer's class; every parent is the nearest recorded ancestor; FS omits 22-39% of layers. So a layer-tree projection from `device` is feasible without the SDK, with class and frame only.

Correction to my own earlier answer in this thread: I said the a11y tree "has no way" to show structure like HStack and the layer tree "has no flag" for accessibility. That overstated it. Out of process that is true; in process the two join exactly (47 of 48 interactive elements have a layer at the same frame), which is what [sightmap-47c1](/sightmap/yaks/47/sightmap-47c1.md) prototyped.

What I ran just now (Burrito, stock build, `device start --probe`, #532): the probe loads and dumps 10 hosts / 3.9 MB / 38 items on the menu, and the raw SwiftUI dump contains Burrito.MenuCard (207 mentions), Burrito.MenuView, the separate Texts ("Classic Burrito" 17 times). The snapshot shows none of it: no `view[type=...]` nodes on any of the five screens. From reading go/device/probe_merge.go (MergeProbe), not from a test: the merge only places a Text under an element whose label already contains it and which has no child with that label, and drops view nodes that end up with no placed text. It was built to split fused labels (Storefront rows). Burrito's texts are already separate a11y elements, so nothing is placed. Raw dumps: matrix/G-probe/ (raw-swiftui-menu.json).

Not done / unknown: the Slack thread Joel linked (Maciej, SimSample probe vs FS vs a11y) could not be read from here; fetch returns the Okta sign-in page and no Slack tool is exposed. I have only the dok's account of it.

[G-probe](sightmap-423b/G-probe.tgz)

#### 2026-11-18T23:09:03Z

*delta:iOS Sightmaps*

Start of the layer-tree projection experiment (Joel: bring probe dumps into congruence with lidar, and drop scaffold nodes from lidar only by a principled rule).

Measured on the Burrito menu (probe dump with the layer walk, SDK-decoded tags used only as ground truth):
- 525 probe layers; FS records 112 nodes, 111 of them are probe layers (same result as the dok: FS tree = layer tree minus omitted layers).
- Without the SDK a layer is class + frame only. 63% are anonymous SwiftUI CALayers (delegate _SwiftUILayerDelegate / _UIInheritedView) that say nothing about what they are. The only SwiftUI layers with a distinctive class are the 33 text-drawing layers (`_TtC7SwiftUI...CGDrawingLayer`), exactly the 33 layers that carry decoded Text, and every decoded-Text layer is one. So Text is recognizable without the SDK; its string is not (it is draw ops).
- Which layers FS omits is not a structural rule I can read off the layer dump. Same-frame single-child tagged layers are mostly absent (139 absent, 24 present), but not all.
- Consequence: the probe's layer tree alone cannot reproduce lidar's tree. The tags (type names, ids) only exist with the SDK. A no-SDK tree must be built from a11y elements + layer frames/classes + the SwiftUI debug graph, as [sightmap-47c1](/sightmap/yaks/47/sightmap-47c1.md) prototyped.
- SwiftUI graph check: on the menu, Burrito.MenuCard appears only inside generic type strings (ForEach<[MenuItem], String, MenuCard>), not as its own graph node, so #532's merge cannot name cards from it here.
Not yet done: the principled-projection design and a node-by-node score.

[three-source-projection/](sightmap-423b/three-source-projection)

[three-source-projection/](sightmap-423b/three-source-projection)

#### 2026-11-18T23:31:06Z

*delta:iOS Sightmaps*

Three-source projection, existence proof on Burrito (5 screens, unmasked).

Thesis: both tools publish the accessibility projection. A node is a component iff it is focusable/tappable, has its own text or value, carries an app id, or is a named structural container (tablist, navigation). Everything else is scaffolding and its children are spliced up. The SDK may add nodes the OS hides; it never invents roles.

Method: normalise each side (probe a11y dump; lidar FS snapshot from the V4 session) and apply the same 12 fold rules (`project.py`). Score = multiset of (id, else text) keys per screen (`score.py`).

Result: 87 shared / 3 probe-only / 8 lidar-only. Tree sizes probe/lidar: signin 6/6, menu 40/42, orders 9/9, account 23/24, cart 12/15. Signin, orders, account match on every key.

Residuals are information differences, not rule gaps:
- lidar has hidden decorations (emoji `🌯`/`🍚` as card text, a `🌯` wrapper id) and the nav bar's own nodes;
- a11y exposes the nav bar's label as the BackButton text, lidar says "Back";
- one truncated label (`Three soft corn…`) and an `All`-tab/drinks label difference.

Not done: lidar-side change, a probe-side merge variant (not #532's label-containment merge), a second app.
Scripts, rules and trees attached (`three-source-projection/`).

#### 2026-11-20T20:20:09Z

*delta:iOS-Sightmaps · kind: move · from: shaving · to: shorn · thread: ksQQ7XXn8LWZS_SVA7rO2UYxbZLOAEE_fZIBxBCA0aLJyrhJPreUvVwLftHG*

moved: shaving -> shorn

#### 2026-11-20T20:20:10Z

*delta:iOS-Sightmaps*

Research complete; continues in [sightmap-0fdb](/sightmap/yaks/0f/sightmap-0fdb.md) (epic) and its children. Superseded by that plan.
