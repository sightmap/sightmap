---
id: sightmap-fbba.5
title: Split wire View from authoring sidecar (Access/Snapshots/SourceFile/Stability/URL)
status: dead
type: task
priority: 3
created: '2026-08-03T20:39:20Z'
parent: sightmap-fbba
---

Move authoring-only fields off the wire View into an authoring sidecar so the serialized View stays lean (name, route, memory, components, requests).

---
▸ 2026-08-03T22:11:22Z

Wire outcome (authoring fields off the serialized View) ALREADY achieved in fbba.1 via json:-". No physical relocation needed for the wire. This yak now only covers OPTIONAL internal cleanliness (moving Access/URL/Snapshots/SourceFile/Stability into a separate authoring struct) -- low value, high churn. Consider slaughtering unless there is a concrete reason to physically separate.

---
▸ 2026-08-12 SLAUGHTERED (obviated). c3a8 landed ViewDef with json:"-" on the

authoring fields (Access/URL/Snapshots/SourceFile/Stability), so the serialized
wire View is already lean — the wire outcome this yak tracked is fully achieved.
All that remained was physically relocating those fields into a separate authoring
struct, which the yak itself judged low-value/high-churn. No consumer needs it.
Revive only if a concrete reason to physically separate emerges.
