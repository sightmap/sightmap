---
id: sightmap-e204
title: Lidar/SDK experiments from the V4 investigation need PRs or a decision
status: shorn
type: task
priority: 2
created: '2026-11-17T23:35:22Z'
parent: sightmap-423b
tags:
- ios
- fullstory
- lidar
---

Local, uncommitted, marked EXPERIMENT, in mn branch joel/ios-sightmaps: (1) comptree.go: SwiftUI node with a selector id counts as named (no wrapper collapse); (2) FSWindowScanner.mm/FSEventTracker: record shadow-encoded Text as viewText for _SwiftUILayerDelegate layers. Both need tests and a decision about shape before a PR. Joel says mn PRs, especially lidar, land easily.

#### 2026-11-17T23:47:45Z

*delta:iOS Sightmaps*

Status of the local experiments (mn branch joel/ios-sightmaps, uncommitted, all marked EXPERIMENT):
1. comptree.convert: SwiftUI node with an id counts as named (no wrapper collapse).
2. comptree.mergeRedundantChild + selectorID(): never fold differently-named SwiftUI nodes; keep the named one.
3. FSWindowScanner.mm / FSEventTracker.{h,mm}: record shadow-encoded Text as viewText on _SwiftUILayerDelegate layers.
Plus a generated-file edit in the local FSSwiftUISelectors copy (accessibilityIdentifier proxies call the original) that belongs in ViewWrapperGenerator.swift (~5292).
Evidence for each: [sightmap-423b](/sightmap/yaks/42/sightmap-423b.md) (notes), [sightmap-7e6a](/sightmap/yaks/7e/sightmap-7e6a.md), [sightmap-60e5](/sightmap/yaks/60/sightmap-60e5.md). Tests: lidar comptree + comps pass, no golden changes.
Needs from here: unit tests for 1+2 (a swiftui id node over a single child; a Toggle-over-UISwitch chain); SDK tests for 3; decide whether the wrapper change needs a flag. Joel: lidar PRs land easily.

#### 2026-11-18T00:25:31Z

*delta:iOS Sightmaps*

Where each change belongs (answering "is this lidar or an experiment?"):
- SDK scanner (FSWindowScanner.mm / FSEventTracker): record shadow-encoded SwiftUI Text as viewText. iOS SDK change. Experiment, needs SDK tests.
- SDK SwiftUI wrapper (ViewWrapperGenerator.swift + regenerated FSSwiftUISelectors.swift): .accessibilityIdentifier proxy calls the original, then sets FS id. iOS SDK change, no longer a hand edit: generator fixed, checked-in FSSwiftUISelectors.swift edited to match (the 2 spots), new generator test fails without the fix and passes with it; all 112 generator tests pass. The regenerate-swiftui-selectors.sh drift check needs the CI Xcode, not run here.
- lidar comptree (convert + mergeRedundantChild/selectorID): do not collapse/fold SwiftUI nodes that carry an app id. Lidar change. Two new TestMobileWrapperFlattening subtests (named wrapper stays; differently named same-role nodes not folded), both fail without the change; comptree + comps suites pass, no golden changes.
Branch: mn joel/ios-sightmaps, uncommitted. Remaining before PRs: SDK-side tests for the text change; drop the EXPERIMENT markers; decide on three separate PRs (SDK scanner, wrapper, lidar).

#### 2026-11-18T23:07:24Z

*delta:iOS Sightmaps*

Read the Slack thread behind the probe question (#project-fs-next, Maciej's reply to Chandler about #532, 3-18 Nov; permalink https://fullstory.slack.com/archives/C0A6UMQR221/p1793748629164369). Summary only; no private text.

- Maciej ran #532's SampleApp (Catalog tab) four ways: a11y tree, `--probe`, FS without the SwiftUI plugin, FS with it. FS + plugin gives the row type (CatalogRow), the app id and separate Title/Maker/Price on real devices without a probe. No raw price value or field names (the Text proxy keeps only the formatted string). Probe gives all of them but is simulator-only. Lidar shows no text for the rows.
- Maciej's lidar finding matches mine: lidar reads only a view's text field, SwiftUI text is draw ops in the capture, so rows come out textless. He adds that without the plugin the text is still in the capture as draw ops ("Socks, Wool, Pair of 2", "$9.99"), so a lidar change to read drawn text would also cover apps that never use the plugin, "which is most of them". My SDK text patch (shadow-encoded Text recorded as viewText) only covers plugin users. Open question: lidar-reads-draw-ops is the broader fix; mine is the narrower SDK fix.
- accessibilityIdentifier dropped by the wrapper: same bug as mine, already fixed in mn#110080 (Nathan; rebased onto master, generator and compile tests, approved by Maciej, ids back in the a11y tree on his build). So [sightmap-7e6a](/sightmap/yaks/7e/sightmap-7e6a.md)'s wrapper change duplicates it. Do NOT open a separate PR for it; keep my generator test only if #110080 lacks the same assertion.
- Second plugin bug, not mine and not reproduced here: `.accessibilityIdentifier("x").accessibilityCustomContent(...)` stops compiling (ambiguous __FsSaccessibilityCustomContent). Martin owns it.
- Asked of me: the FSWindowScanner text change as its own PR with Martin as reviewer. Joel replied he has not yet vetted whether the local changes are worth landing; no PR opened.
- Joel's stated bar: `sightmap device` must give trees at least congruent to lidar's, with or without FS identifiers, or it is not useful without the SDK. Maciej's data point: probe tree shape (CatalogRow > view[type=CatalogRow] > Title/Maker/Price) lines up with FS (NavigationLink > SimSample.CatalogRow > HStack/VStack > Text x3), far closer than the flat a11y tree.

Effect on [sightmap-e204](/sightmap/yaks/e2/sightmap-e204.md): the wrapper change drops out (landed upstream as #110080); the lidar comptree rules and the SDK/lidar text question remain.

#### 2026-11-20T20:20:07Z

*delta:iOS-Sightmaps*

Retired in favour of [sightmap-0fdb](/sightmap/yaks/0f/sightmap-0fdb.md). The wrapper-id SDK change landed upstream (mn#110080); the lidar comptree changes are superseded by mn#116669 and draft mn#117017; the remaining parts are tracked as [sightmap-d230](/sightmap/yaks/d2/sightmap-d230.md) (lidar projection), [sightmap-c96e](/sightmap/yaks/c9/sightmap-c96e.md) (draw-op text, supersedes the SDK scanner text patch) and [sightmap-223a](/sightmap/yaks/22/sightmap-223a.md) (AX in capture). Local experiment commit preserved on mn branch `joel/ios-sightmaps-experiments`.

#### 2026-11-20T20:20:08Z

*delta:iOS-Sightmaps · kind: move · from: hairy · to: shorn · thread: ksQQ7XXn8LWZS_SVA7rO2UYxbZLOAEE_fZIBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shorn
