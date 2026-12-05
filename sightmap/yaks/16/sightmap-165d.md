---
id: sightmap-165d
title: Export snapshot tree types (annotated node and snapshot) so consumers stop re-declaring them
status: hairy
type: task
priority: 3
created: '2026-11-05T17:22:12Z'
tags:
- snapshot
- spec
- cli
---

Any consumer of a sightmap snapshot tree (`*.snap.tree.json`, or `--json` annotated output) should be able to parse it with the reference library instead of re-declaring the schema.

Today [cmd/sightmap/cmd_snapshot_json.go](code:go/cmd/sightmap/cmd_snapshot_json.go) has `annotatedNode`, an unexported "strict superset" of `ComponentNode` (plus component, memory, props), and `annotatedOutput{view, route, tree}`. Still unexported on `main` at 1e5967e.

Do:

- Export them (e.g. `sightmap.AnnotatedNode` and `sightmap.AnnotatedSnapshot`), plus a Load/Parse helper for both shapes (the bare tree and the annotated document).
- Consider whether the tree JSON shape belongs in spec/conformance (`component-schema.md` already describes the field contract).

Why now: surveyor's `capture/capture.go` mirrors `sightmap.ComponentNode` by hand, from before it depended on this module. Two drifts already: it reads classes from `attrs["class"]` where `sightmap.Element` has `Id`/`Classes` split out, and `IsVisible` defaults differently (`*bool` absent means visible vs `ComponentNode.UnmarshalJSON` defaulting to true).

The surveyor half (make `capture.Node` wrap or embed `sightmap.ComponentNode`, keeping its derived fields in a side struct) stays in the surveyor farm, as survey-2c5e, until this lands.

Split from the surveyor farm (survey-2c5e).
