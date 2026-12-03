---
"@sightmap/sightmap": patch
---

`sightmap device --probe` builds the snapshot tree from the app's in-process accessibility tree, reduced by the shared `projection` rules, instead of the out-of-process one. Containers the app marks with an identifier (a list, a card made with `.accessibilityElement(children: .contain)`) now appear as nodes, so components can select and nest on them. Without `--probe`, or on a system sheet, snapshots are unchanged.
