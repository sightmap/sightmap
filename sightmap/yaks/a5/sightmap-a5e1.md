---
id: sightmap-a5e1
title: Carry interactive-state attributes (checked/selected/disabled/expanded) as attr=-readable (SEP-0013 remainder)
status: hairy
type: feature
priority: 2
created: '2026-09-10T17:25:36Z'
tags:
- extraction
- match
source: https://github.com/sightmap/sightmap/issues/443
---

Last unshipped surface of SEP-0013 (accepted): make a node's interactive state attr=-readable. Today CDP's checked/selected/disabled/expanded land in compNode.Properties via mergeA11Y (go/extract/build.go) but extract 'attr=NAME' reads Element.Attrs, populated only from literal DOM attributes in probe.js -- so native .checked with no aria-checked attr is unreachable, the exact case SEP-0013 targets. Carry the four states onto the observed attribute set (normalized true/false), ensure 'extract: attr=<state>' reads them live+offline, add the state MUST to spec/v1/schema.md + a conformance fixture, and REMOVE the 'Implementation status' section from spec/seps/0013-richer-node-data.md once landed (SEP-0013 then fully implemented). Lineage: [sightmap-6321](/sightmap/yaks/63/sightmap-6321.md) (extraction primitives; PointsToggle native .checked gap) and [sightmap-a15b](/sightmap/yaks/a1/sightmap-a15b.md). Tracked externally as GH #443. NOT this yak: the text/accname pin (a separate deferred SEP-0013 item, already documented in the SEP).

#### 2026-09-10T17:28:29Z

*agent*

Ready/next: the tracked remainder of SEP-0013 (Accepted) -- the interactive-state attribute surface. Lineage [sightmap-6321](/sightmap/yaks/63/sightmap-6321.md) + [sightmap-a15b](/sightmap/yaks/a1/sightmap-a15b.md) now shorn. External: GH #443. Done-definition includes removing the Implementation status section from spec/seps/0013-richer-node-data.md once schema.md gains the state MUST.