---
id: sightmap-3d10
title: 'SEP-0010 library: offline extractor + matcher wiring + grammar validation'
status: shorn
type: hairy
priority: 2
created: '2026-08-28T03:36:07Z'
parent: sightmap-3b7f
tags:
- sightmap
- sep-0010
- library
---

Core behavior. In go/sightmap: drop Transform from ComponentPropertyDef. Implement offline property extraction resolving text (from ComponentNode.Name), attr=NAME (from Element.Attrs), PATH.prop, and exists:PATH over the matched tree. Wire into match.Matcher.Match to populate ComponentMatch.Properties, post-order/bottom-up: a PATH segment resolves to a descendant node whose ComponentMatch name equals the segment, first in document order. Add checkComponentProperties validation: reject unrecognized extract modes (the grammar half of issue #284) plus duplicate property names within a component (coordinate with yak [sightmap-abc0](/sightmap/yaks/ab/sightmap-abc0.md) so the dup-name rule is not implemented twice). DOUBLE-CHECK: bottom-up ordering resolves nested PATH refs correctly; multi-match child picks first-in-document-order; names unique per parent; descend-only makes cycles impossible; ComponentMatch.Property lookup still works; render.mergedProps consumes the new values with no change.

#### 2026-08-28T16:16:35Z

PR #286 open (branch sep-0010-library). DONE: offline extractor go/match/component_props.go resolving text/attr=/PATH.prop/exists:PATH over the matched tree, wired into Matcher.Match (no live DOM); MatchQuery.Def threads the exact def (removed colliding byName lookups in Match + NamesForChain); dropped transform from component ComponentPropertyDef + raw loader + unknownfields + stats; checkComponentProperties validation (dup-name + extract grammar). Tests added (component_props_test, validate_component_test); go test ./... + gofmt + vet clean; changeset (minor). This is the #282 offline-evaluation deliverable FS pulls back. INTERIM: live observe.ExtractProperties still runs on snapshot path and would overwrite with old-grammar values -> retired in eccb (next).