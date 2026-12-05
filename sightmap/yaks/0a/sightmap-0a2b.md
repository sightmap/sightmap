---
id: sightmap-0a2b
title: Shared mobile projection package in the sightmap Go module
status: shorn
type: task
priority: 2
created: '2026-11-20T20:19:25Z'
parent: sightmap-0fdb
tags:
- ios
- congruence
- spec
- jira
source: https://fullstory.atlassian.net/browse/FSNEXT-771
---

Put the thesis (see parent) in code once. A neutral node (role, id, name, value, state, frame, kids) and the fold rules, in the sightmap Go module so `device` and lidar each write a small adapter into it, as for web.

Start from `three-source-projection/` attached to [sightmap-423b](/sightmap/yaks/42/sightmap-423b.md) (project.py has 12 rules; they were tuned on Burrito and are not yet principled). Fix the known residuals as rules, not special cases: UIKit-derived ids (nav-bar title) are not app ids; a control with a hidden icon child; nav bar title from its heading.
Deliverable: package, tests, and a conformance fixture set under `spec/` or `go/` (Burrito's five screens, probe-side and lidar-side inputs with the expected projected tree). Needs an SEP only if it changes spec semantics; a mobile-tree section of the spec may be warranted, decide when writing.
Verify: both inputs for each Burrito screen project to the same tree except documented superset nodes.

#### 2026-11-20T21:07:31Z

*delta:iOS-Sightmaps*

Design note, 2026-11-20. The sightmap module already has the web version of this filter: `go/render` `Filter`/`decide`/`convert` over `sightmap.ComponentNode` (makeTransparent for role "none", AX-ignored and empty generic nodes; solo-text folded into the name; same-name child suppression). Lidar's `comptree.convert` is a port of it with mobile cases piled on. So the shared mobile rules belong in that package (extend `decide`/`convert`), not a parallel one: one rule set, web and mobile. The neutral input is `sightmap.ComponentNode` (role, name, element id, state, bounds, children), which `device` already produces; lidar converts its tree to ComponentNode (it already builds sightmap matches on it).
Conformance fixtures: Burrito's five screens, probe-side and lidar-side, with the expected projected tree from the Python reference (`three-source-projection/` on [sightmap-423b](/sightmap/yaks/42/sightmap-423b.md)).

#### 2026-11-20T21:10:28Z

*delta:iOS-Sightmaps*

First cut committed locally (sightmap worktree, branch proj/shared-mobile-projection, not pushed): `go/projection` is a Go port of the 12 Python rules on a neutral `Node{Kind,ID,Text,Kids}`, with Burrito fixtures (5 screens x device and lidar side, in and expected out; generated from the Python reference, so Go and Python agree by construction on these inputs) and a test that the two producers' projections have the same identifying nodes except for listed residuals (menu 4, cart 5: truncated AX label, UIKit-derived navigation ids and title, back-button label, hidden image).
Deviation from the earlier design note: it is a standalone package on a neutral node, not an extension of `render.decide`. Reason: `render` works on `sightmap.ComponentNode` with web roles (generic, StaticText); the mobile rules need kinds (tablist, navigation, list) and id hand-offs that don't exist there. The next step is adapters (ComponentNode -> Node, and back for rendering) once `device` and lidar call it; whether `render.Filter` and `projection` then merge is open.
Fixture note: inputs are real Burrito (fictional app, unmasked) probe dumps and an FS capture of it, reduced to kind/id/text; no user data.
Not done: adapters, UIKit-derived-id predicate in the package (producers must drop them), a spec section.

#### 2026-11-20T21:40:33Z

*delta:iOS-Sightmaps*

PR opened (draft): https://github.com/sightmap/sightmap/pull/561 (branch proj/shared-mobile-projection, base main, one commit + changeset). Checks run: go build ./..., go test ./projection ./render ./sightmap, gofmt, go vet. Not run: full suite, CI.

#### 2026-11-23T20:56:09Z

*Joel Webber · kind: move · from: hairy · to: shaving*

moved: hairy -> shaving

#### 2026-11-23T22:17:58Z

*delta:iOS-Sightmaps*

Role vocabulary: device says tabbar/navigationbar/heading/image, lidar says tablist/navigation/navigation/img for the same nodes (see doks/topics/ios-device-lidar-alignment.md). The projection's neutral kinds (tablist, tab, navigation, heading, img, group) should be the one vocabulary both adapters emit; add it as a rule and a test. device's Normalize currently maps them to its own helper names.

#### 2026-11-23T22:55:20Z

*delta:iOS-Sightmaps*

Rule to add: an app-defined type name (from the plugin's tag, e.g. burrito.labeledswitch, Burrito.MenuCard) makes a node named, like an app identifier; when a type-named node folds with an id-named child, both must survive or the type name must move with the id. Evidence on [sightmap-743c](/sightmap/yaks/74/sightmap-743c.md).

#### 2026-11-25T21:01:16Z

*delta:iOS-Sightmaps*

Retired to Jira, 2026-11-25: FSNEXT-771 (https://fullstory.atlassian.net/browse/FSNEXT-771), under epic FSNEXT-767, which the team now owns. #561. Plan and findings: /doks/topics/ios-device-lidar-alignment.md. Further work is tracked in Jira, not here.

#### 2026-11-25T21:01:22Z

*delta:iOS-Sightmaps · kind: move · from: shaving · to: shorn · thread: ksQQ7XXn8LWZS_SVA7rO2UYxbZLOAEE_fZIBxBCA0aLJyrhJPreUvVwLftHG*

moved: shaving -> shorn
