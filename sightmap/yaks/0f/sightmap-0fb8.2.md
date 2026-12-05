---
id: sightmap-0fb8.2
title: '''Offline matcher parity: capture id/placeholder as matchable, fix svg className'
status: shorn
type: bug
priority: 2
created: '2026-07-26T18:27:45Z'
parent: sightmap-0fb8
tags:
- match
- selectors
- visibility
- loudness
source: https://github.com/sightmap/sightmap/issues/41
---

Split from [sightmap-0052](/sightmap/yaks/00/sightmap-0052.md) (the parity half; the warn-only sel-probe cross-check shipped first). Bring the offline node model to parity with the live DOM so 'verified' selectors behave the same in snapshot/coverage/capture: (1) capture id as a matchable attribute (or teach the matcher) so [id^=...] works offline — id is currently a dedicated node field, so attribute selectors on it match 0 offline; (2) capture placeholder and common non-class form attributes so selectors on them match offline; (3) fix svg className extraction (SVGAnimatedString) so [class] on svg and :has(svg.lucide-x) match offline. ALSO reconcile the authoring skill's [class*=] guidance: live testing on burrito showed [class*=menu-card] matches 35 OFFLINE (class IS captured there), contradicting the old 'always matches 0' hard-rule — nail down exactly when class is/isn't captured and document it precisely. Needs the Plane repro (id/placeholder/svg-lucide) for validation. Origin: Plane eval D6.

#### 2026-07-27T21:22:04Z

Shipped as PR #82 (branch matcher-parity). Three fixes: (1) matcher resolves id/class attribute selectors to the dedicated SelectorPart.Id/Classes fields (effectiveAttrValue) so [id^=issue_] etc. match offline; (2) probe.js keyAttrs += placeholder; (3) probe.js uses classList not className (className is SVGAnimatedString on svg, which threw and dropped the whole selector) so svg classes/lucide match. Added conformance fixture 012-id-class-field-attrs. Corrected authoring skill + docs/cli/selectors.mdx (removed the false 'class/id attr selectors dont work offline' claims); regenerated go/skills mirror. Validated live on Plane via sel-probe: svg.lucide 0->16, [id^=headlessui-menu] 0->4, input[placeholder] 0->1, all divergence warnings gone. Full go checks + spec validate:conformance clean. Awaiting merge.