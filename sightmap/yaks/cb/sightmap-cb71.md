---
id: sightmap-cb71
title: 'Probe: find workarounds for the SwiftUI debug-graph trap'
status: shorn
type: task
priority: 3
created: '2026-11-20T20:19:30Z'
parent: sightmap-0fdb
depends_on:
- sightmap-e857
tags:
- ios
- probe
- investigation
- jira
source: https://fullstory.atlassian.net/browse/FSNEXT-769
---

Investigate workarounds for SwiftUI's serializer trap in `makeViewDebugData`: a SwiftData @Query view inside a NavigationStack/TabView traps in `_ViewDebug.Data.SerializedAttribute.encode` (JSONEncoder.unkeyedContainer, EXC_BREAKPOINT) and kills the app ([sightmap-e857](/sightmap/yaks/e8/sightmap-e857.md), doks/topics/ios-view-trees.md "The probe crash"). Recovering with a signal handler and longjmp lets the dump return but SwiftUI later crashes in swift_beginAccess (skipped exclusivity unwind).
Ideas to try: avoid the trap rather than survive it (pre-flight on SwiftData/ModelContext in the app; graph a subset of hosts; per-host class skip learned in advance), run the serialization in a way that isolates the failure, other SWIFTUI_VIEW_DEBUG masks, swizzling the encoder, whether newer iOS fixes it. Output: what works, with a repro app, and what the probe should do by default.

[mirror-walk](sightmap-cb71/mirror-walk.tgz)

#### 2026-11-24T22:23:12Z

*delta:iOS-Sightmaps*

Workaround found (24 Nov 2026, iPhone 17 Pro simulator, iOS 26.2): read the graph with Swift `Mirror` instead of letting SwiftUI JSON-encode it.

- `_UIHostingView._viewDebugData()` (public in the SwiftUI interface, underscored) returns `[_ViewDebug.Data]`. Building that array does not trap; the trap is only in `SerializedAttribute.encode` during JSON encoding.
- `mirror2.swift` (attached, `mirror-walk.tgz`) walks each `Data` with `Mirror`: `data` is `Dictionary<_ViewDebug.Property, Any>` (type, value, position, size), `childData` is `[Data]`. It reflects each value two levels deep, as an encoder would.
- On the e857 repro app (rebuilt from `Repro.swift` with plain `swiftc`): `nav-query`, `tab-nav-favsort`, `tab-favsort` all survive (97 / 243 / 176 nodes) and the walk reaches the @Query screen's `Text`. Control: the JSON probe still kills `nav-query` on this iOS.
- Same app, same moment, Burrito sign-in: Mirror walk 1221 nodes over 10 hosts, JSON graph 1221 nodes over 10 hosts.
- Costs: 1.15 s for Burrito sign-in (reflecting every value; the probe doesn't need most values, so this should drop). Relies on the private stored fields `data`/`childData`; the probe would need Swift, and its output should record the iOS version.
Not done: reading values the probe uses today (Text strings, formats) through Mirror; a real-device or other-iOS check; Storefront's detail screen.

#### 2026-11-25T21:01:13Z

*delta:iOS-Sightmaps*

Retired to Jira, 2026-11-25: FSNEXT-769 (https://fullstory.atlassian.net/browse/FSNEXT-769), under epic FSNEXT-767, which the team now owns. The Mirror walk (attached here) is the existence proof the ticket builds on. Plan and findings: /doks/topics/ios-device-lidar-alignment.md. Further work is tracked in Jira, not here.

#### 2026-11-25T21:01:21Z

*delta:iOS-Sightmaps · kind: move · from: hairy · to: shorn · thread: ksQQ7XXn8LWZS_SVA7rO2UYxbZLOAEE_fZIBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shorn
