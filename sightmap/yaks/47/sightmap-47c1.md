---
id: sightmap-47c1
title: Prototype joining in-process a11y elements to the CALayer dump by frame
status: shorn
type: task
priority: 2
created: '2026-11-16T21:26:51Z'
parent: sightmap-1add
tags:
- ios
- probe
- jira
source: https://fullstory.atlassian.net/browse/FSNEXT-770
---

Question from the iOS review ([sightmap-1add](/sightmap/yaks/1a/sightmap-1add.md)): is there a viable path to congruent trees from the simulator without the Fullstory SDK? Our measurements say the CALayer tree, Fullstory's recorded tree and the accessibility tree are projections of one structure (see [How congruent are the trees?](https://github.com/cowpaths/joel/blob/yaks/doks/topics/ios-view-trees.md#how-congruent-are-the-trees)), and the layer dump has no identifiers or text.

Prototype, in throwaway copies only: join the in-process accessibility elements to the layer dump by frame, and measure against Fullstory's recorded tree on the potemkin Burrito apps (FS-free) and Storefront. Success is how often the join puts the right identifier on the right layer, and what is left over.

#### 2026-11-16T21:26:54Z

*delta:iOS Sightmaps · kind: move · from: hairy · to: shaving · thread: ksQQ7XXn8LWZS_SVA7rO2UYxbZLOAEE_fZIBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

[ios-join](sightmap-47c1/ios-join.tgz)

#### 2026-11-16T21:34:40Z

*delta:iOS Sightmaps*

First result for the frame join. Scripts, dumps and results are attached (`ios-join.tgz`). All of it ran in throwaway files under `~/work-scratch/ios`; nothing in a repo was changed.

## What was built

`join_proto.py`: for each in-process accessibility element that has an identifier or label, find the CALayer it belongs to by screen frame. Order: a layer with the same frame (1.5 pt), preferring SwiftUI-owned ones and taking the deepest; else the smallest SwiftUI layer that encloses it within 2x its area; else the outermost SwiftUI layers inside it. It is the same rule family as Chandler's C1 prototype (#115222), done outside the SDK on the probe's layer dump.

Needs the probe's layer dump to carry each layer's address, which #532 does not currently do (one-line patch in the attachment).

## Results

**Placement (every element got a layer):** Burrito 5 screens, 41 identifiers: 40 placed. Storefront 6 screens, 70 identifiers: 67 placed. No element failed to find a layer. The few misses are `other` containers (`menu.list`, `shop.list`, `detail.gallery`) that have an accessibility node but no layer of their own at that frame.

**Is the pick a layer Fullstory records? (Storefront only, since Burrito has no SDK):** every SwiftUI id node on screen landed on a layer Fullstory recorded, 20 of 20. Over all nodes it is 20 of 40; the other 20 are the off-screen category chips (x from 478 to 1171), which Fullstory does not record because they are not on screen. So the join is reliable for what is visible.

**What the join gives you:** the identifier on a layer whose Fullstory tag is `swiftui`. It does not give a type or text. It recovers exactly what C1 would put in the recording.

**Text elements (Burrito menu):** 17 of 17 text elements found a layer at their exact frame, and all 17 are SwiftUI drawing layers. So labels can also be placed, one layer per text.

## What it does not show

- **Ambiguity is real but benign so far.** On Burrito screens 13 to 22 of the elements share their exact frame with more than one layer, and the rule picked the deepest SwiftUI one. I checked the pick against Fullstory's recorded layers only on Storefront; I did not check it against what a human would call correct.
- **One app family.** Burrito and Storefront are both simple SwiftUI apps with standard lists, tabs and buttons. Nothing here tests overlapping or nested identifiers, custom drawing, or a `ScrollView` of buttons beyond the Storefront chips.
- **Burrito cannot be checked against Fullstory** until an FS build exists; the placement numbers there are only that.
- Not measured: cost of doing this inside a live session, or whether it survives animation.

#### 2026-11-25T21:01:15Z

*delta:iOS-Sightmaps*

Retired to Jira, 2026-11-25: FSNEXT-770 (https://fullstory.atlassian.net/browse/FSNEXT-770), under epic FSNEXT-767, which the team now owns. Frame join becomes the accessibility-leaf join onto the debug graph. Plan and findings: /doks/topics/ios-device-lidar-alignment.md. Further work is tracked in Jira, not here.

#### 2026-11-25T21:01:26Z

*delta:iOS-Sightmaps · kind: move · from: shaving · to: shorn · thread: ksQQ7XXn8LWZS_SVA7rO2UYxbZLOAEE_fZIBxBCA0aLJyrhJPreUvVwLftHG*

moved: shaving -> shorn
