---
id: sightmap-0fdb
title: 'Congruent mobile component trees: sightmap device and lidar share one projection'
status: shorn
type: task
priority: 2
created: '2026-11-20T20:18:58Z'
parent: sightmap-1add
tags:
- ios
- congruence
- lidar
- probe
- jira
source: https://fullstory.atlassian.net/browse/FSNEXT-767
---

Goal (Joel, 2026-11-20): a sightmap authored against the iOS Simulator with `sightmap device` must keep working, and be extendable, against production-captured sessions read through lidar. So both tools must publish the same component tree, and the hooks (id, role, name/text, type) a corpus relies on must exist on both ends.

Evidence: [sightmap-423b](/sightmap/yaks/42/sightmap-423b.md) (research; Burrito, five screens, unmasked). Scripts, rules, trees and scores are attached there (`three-source-projection/`). Rules applied identically to the probe's in-process accessibility (AX) tree and to a lidar snapshot gave 88 shared / 2 probe-only / 7 lidar-only keyed nodes; tree sizes probe/lidar 6/6, 40/42, 9/9, 23/24, 12/15. One app, five screens, rules written while looking at those trees, so it shows the thesis is workable, not that it generalises.

## Thesis (the projection both tools publish)
A node is a component iff it can be perceived or operated as its own thing: focusable or tappable, has its own text or value, carries an app id, or is a named structural container (tablist, navigation). Everything else is scaffolding and its children are spliced up. The SDK may add nodes the OS hides (decorations); it never invents roles. Superset is fine: lidar may carry nodes `device` lacks, never the reverse.
IDs the platform derives (UIKit nav-bar title ids, Android scaffold ids) are not app ids; corpora should not key on them.

## Decisions so far (Joel, comments on the design discussion)
- In-process tree (DYLD injection) is the primary source for `device`; out-of-process AX is only a fallback. Apps not launched through `sightmap` are out of scope.
- SwiftUI debug graph (private SPI) is on by default, with a temporary opt-out flag. A pre-flight skip for the known SwiftData @Query trap must say so in the output so users and agents can react. Record the iOS version/build in the dump so SPI breakage is quick to fix.
- Lidar: replace the mobile collapse with the projection by default; no compatibility burden (about zero users), keep the code simple.
- Shared projection code lives in the sightmap Go module and lidar imports it, as for web.
- Hidden decorations and text we cannot extract yet: superset is fine.
- Prefer not to use text as a hook in corpora; where we must, both ends must extract it the same way.
- Layer the PRs small. `device` may start with lowest-common-denominator hooks (ids, roles, types that lidar already has) while the text and AX investigations run.

## Known gaps (why the tools differ today)
1. Text: `device` uses AX labels; lidar reads only a view's text field, and SwiftUI text is draw ops in the capture. Strings are in the capture; no decoder in lidar yet.
2. AX data: the capture holds no accessibility traits and only `label` plus UIKit ids; SwiftUI ids and roles reach lidar only through the FS SwiftUI plugin. The Simulator probe sees all of it.
3. Parity today: a non-plugin app gives `device` more hooks than lidar. A plugin app (post mn#110080) gives lidar ids and types but still no text.

Children: shared projection package, `device` in-process, lidar projection, text (lidar, probe), AX in capture, serializer-trap workarounds, second app.

#### 2026-11-20T20:20:06Z

*delta:iOS-Sightmaps*

Corrections and state, 2026-11-20.

Score correction: my scoring parser cut lidar ids at the first space, so `#🌯 Burrito Co.` read as `🌯`. Fixed in `three-source-projection/project.py` (attached to [sightmap-423b](/sightmap/yaks/42/sightmap-423b.md), the attachment is the older copy; rerun gives 88 shared / 2 probe-only / 7 lidar-only). The "hidden `🌯` wrapper id" I reported earlier was that bug: it is the nav bar's UIKit-derived title id. Remaining residuals are the nav bar (back-button label: AX uses the bar button's label = previous screen title, lidar records the chevron image's label "Back"; both sides have `#BackButton`), one truncated text, and lidar-only hidden decorations (emoji badges) and the title.

mn state: the checkout was moved to `green`. My three experiment changes were in one commit on it (b8bdcaa0338: named SwiftUI nodes not collapsed, no folding of differently named nodes, SDK scanner text patch, a generator test). Moved to branch `joel/ios-sightmaps-experiments` (local only); local `green` reset to origin/green. Lidar parts are superseded by mn#116669 (merged) and draft mn#117017; wrapper-id SDK fix is mn#110080 (merged).

Relation to the selector-id PRs (read: #117017's commit message and `ids_mobile.go`; not its full comptree diff; #116606's description and `helpers.go`):
- `ids_mobile.go` (`idNotTransferable`: Android scaffold ids, UIKit nav-bar views, ids that repeat masked text) is the same judgement as the thesis's "platform-derived ids are not app ids". It should become the app-id predicate the shared projection uses, so it stays.
- comptree's `takeId` hand-off (id of a folded wrapper moves to the survivor) is the projection's R1/R6 done piecemeal. If the projected node carries the id as an attribute, as the device tree does (`identifier`), the ancestor-part / `:has()` selector rendering in #117017 is only needed for `lens=full`. Hypothesis, to check when [sightmap-d230](/sightmap/yaks/d2/sightmap-d230.md) starts: projection replaces the fold sites, #117017's selector rendering shrinks or goes.
- #116606's `in:tag#id` ancestor naming for unnamed taps becomes unnecessary on mobile if taps land on the projected control, which carries the id. Hypothesis.
Recommendation: keep #117017 as a draft until [sightmap-0a2b](/sightmap/yaks/0a/sightmap-0a2b.md) has a design, then decide whether to land it (it fixes real mislabelled selectors in `lens=full` today) or fold it into [sightmap-d230](/sightmap/yaks/d2/sightmap-d230.md).

#### 2026-11-23T20:56:07Z

*Joel Webber · kind: move · from: hairy · to: shaving*

moved: hairy -> shaving

#### 2026-11-23T21:25:00Z

*delta:iOS-Sightmaps*

Written up for Chandler and Maciej: [iOS: aligning sightmap device and lidar component trees](https://github.com/cowpaths/joel/blob/yaks/doks/topics/ios-device-lidar-alignment.md): the Burrito menu three ways, ids reaching each tool (device 59 of 59, stock SDK 26, plugin 59), the four changes, caveats. PRs: #561 (projection package, draft, one commit + a small follow-up), #562 (device builds its tree from the in-process tree, draft, stacked on #532, also carries #561 until it lands).

#### 2026-11-24T22:23:12Z

*delta:iOS-Sightmaps*

Rollup, 24 Nov 2026. The dok is rewritten as the plan: /doks/topics/ios-device-lidar-alignment.md (goals, where each tree comes from, target, plan, open questions, what was dropped). Main corrections since the last note:
- Structure for uninstrumented `device` comes from the SwiftUI debug graph, not the accessibility tree (flat inside SwiftUI cells). #562 needs reworking to build from the graph with AX leaves joined by frame. Checked on Burrito's spice row; whole screens not yet compared.
- The "88 shared" score compared nodes, not nesting.
- AX data in the capture ([sightmap-223a](/sightmap/yaks/22/sightmap-223a.md)) is dropped: SwiftUI builds AX nodes only with assistive tech active (simulator check + Maciej's phone spike).
- Debug-graph crash: a Mirror walk avoids it ([sightmap-cb71](/sightmap/yaks/cb/sightmap-cb71.md)).

#### 2026-11-25T21:01:20Z

*delta:iOS-Sightmaps*

Retired to Jira, 2026-11-25: FSNEXT-767 (https://fullstory.atlassian.net/browse/FSNEXT-767), under epic FSNEXT-767, which the team now owns. Children map: cb71/e857 -> FSNEXT-769, 47c1/91b1 -> FSNEXT-770, 0a2b -> FSNEXT-771, d230 -> FSNEXT-772, 743c -> FSNEXT-773, 8065 -> FSNEXT-774; text yaks c96e/267f -> the epic. 223a was dropped (no AX in capture). Plan and findings: /doks/topics/ios-device-lidar-alignment.md. Further work is tracked in Jira, not here.

#### 2026-11-25T21:01:27Z

*delta:iOS-Sightmaps · kind: move · from: shaving · to: shorn · thread: ksQQ7XXn8LWZS_SVA7rO2UYxbZLOAEE_fZIBxBCA0aLJyrhJPreUvVwLftHG*

moved: shaving -> shorn
