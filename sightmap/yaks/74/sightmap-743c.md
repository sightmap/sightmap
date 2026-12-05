---
id: sightmap-743c
title: 'Type names and modifier tags: what device can share with lidar'
status: shorn
type: task
priority: 2
created: '2026-11-23T22:17:57Z'
parent: sightmap-0fdb
tags:
- ios
- probe
- congruence
- investigation
- jira
source: https://fullstory.atlassian.net/browse/FSNEXT-773
---

Chase to ground whether `device` can show the SwiftUI view-type names (and modifier names) the FS plugin records, without ever differing silently from lidar. Do not expose graph-derived type names in snapshots until this is settled.

Findings so far (Burrito menu; data in ~/work-scratch/ios, dumps-v4s3 for the plugin's layer tags, matrix/G-probe/raw-swiftui-menu.json for the stock debug graph):
- Plugin layer tags: 215 type tags (18 distinct: framework types plus the app's MenuCard x6, MenuView, MenuStack, MainTabs, RootView), 156 modifier tags (name only), 30 id tags.
- Stock SwiftUI debug graph: no app view struct appears as a node of its own except RootView and MainTabs. MenuCard, MenuView and MenuStack appear only inside generic type strings (`ForEach<Array<MenuItem>, String, MenuCard>`, 153 mentions of MenuCard), and no view instance is printed as a value. So the graph says "a ForEach whose row type is MenuCard, six items", not "this layer is a MenuCard". My earlier statement that the graph and the plugin give the same type name was wrong.
- Lidar has type names only for plugin-instrumented apps; a stock capture has none. So on a stock app a type name is not a shared hook whatever device can read.

Questions:
1. Can the probe read the plugin's layer tags in an instrumented app (it lives in the same process; my earlier layer probe decoded them through SDK internals, which is private API and fragile)? If so `device` gets exactly lidar's values for instrumented apps.
2. What rule in SwiftUI decides which view structs get a node in the graph (first principles, not trial and error)?
3. If graph-derived names can be made exact only with a rule validated on a second app, is that worth it, or do we show type names only from the plugin's tags and nothing otherwise?
4. Modifier names: only worth exposing if a corpus would select on them; they carry no arguments.

Recommendation until answered: type names only from the plugin's layer tags, shown with their source, never from the graph.

#### 2026-11-23T22:55:20Z

*delta:iOS-Sightmaps*

Lidar does show app type names: in the plugin capture of account, `selector=burrito.labeledswitch[package="Burrito"]` and `burrito.segmentedcontrol`. On the menu, no `burrito.menucard` survives in lidar's tree although the SDK tagged six layers `Burrito.MenuCard`: the tagged layer's only child carries `menu.card.*`, and lidar's fold kept the id-bearing child. Probably my local experiment (when only one of parent/child is named, the named one survives), so the type name was lost by the fold, not the capture. The SDK sets the tag in FSSelector.m (computeSelectorFromView, ~L928: a negative denormal shadowRadius looked up via FSSwiftStuff.lookupRadius gives tagName).
Consequence for the projection ([sightmap-0a2b](/sightmap/yaks/0a/sightmap-0a2b.md)): a node carrying an app type name must count as named, or lidar's tree loses the one hook device can only get from the plugin. And for change 5: the probe could read the same tag with the same lookup, but lookupRadius is SDK-internal; need a supported way.

#### 2026-11-25T21:01:17Z

*delta:iOS-Sightmaps*

Retired to Jira, 2026-11-25: FSNEXT-773 (https://fullstory.atlassian.net/browse/FSNEXT-773), under epic FSNEXT-767, which the team now owns.  Plan and findings: /doks/topics/ios-device-lidar-alignment.md. Further work is tracked in Jira, not here.

#### 2026-11-25T21:01:23Z

*delta:iOS-Sightmaps · kind: move · from: hairy · to: shorn · thread: ksQQ7XXn8LWZS_SVA7rO2UYxbZLOAEE_fZIBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shorn
