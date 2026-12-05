---
id: sightmap-4c1d
title: Reconcile SEP statuses with implementation reality
status: hairy
type: chore
priority: 3
created: '2026-07-26T16:46:24Z'
tags:
- spec
- docs
---

All of spec/seps/0001-0003 are marked 'status: Draft', but reality differs per SEP — reconcile each: (1) SEP-0002 (component-ref / $ref) IS implemented (loader expands $ref) and in the spec/docs -> finalize its status (Accepted/Final). (2) SEP-0001 (dependencies-field) is still marked Draft AND is NOT implemented — the loader drops 'dependencies:' (same gap as [sightmap-074a](/sightmap/yaks/07/sightmap-074a.md)); do NOT mark it accepted — either keep Draft or implement the field first. (3) SEP-0003 (component-properties) is being accepted via [sightmap-2c50](/sightmap/yaks/2c/sightmap-2c50.md) — update its status as part of that work. Net: this chore is just SEP-0002 finalization + making sure 0001/0003 statuses match their true impl state. Local-only.
