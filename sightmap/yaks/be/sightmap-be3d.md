---
id: sightmap-be3d
title: 'Component id: — optional, tool-owned opaque identity for round-tripping (tiny SEP + schema + loader)'
status: hairy
type: feature
priority: 1
created: '2026-09-27T19:07:54Z'
tags:
- spec
- sep
- schema
---

Add an optional id: string to component definitions: an opaque, tool-owned marker whose only job is to let an authoring tool reconnect a YAML component to its own records across independent edits on both sides. By fiat -- a tiny SEP, schema, loader and validation; Joel will land it.

Why a new field. The component schema is additionalProperties: false, and every existing field is the wrong home: tags are surfaced to consumers with union semantics, memory is surfaced to agents, source is a file path, and YAML comments get lost. description is the only unsurfaced field and using it would be abuse.

What it buys (from jev's side, notes/10-identity-and-correspondence.md in the jev repo): edits map back trivially, an addition is an id-less node, a deletion is a vanished id, and a MOVE becomes detectable (an id appearing under a new parent) where today it is indistinguishable from remove + add. Because the YAML is the checked-in artifact, a tool can rebuild its state from it.

Semantics to pin in the SEP:
  - opaque: no structure, no meaning to matchers; MUST NOT affect matching, rendering or snapshot output;
  - optional, and tool-owned: humans may leave it alone or delete it; deleting it degrades a tool to whatever matching it did before;
  - unique within a corpus is a SHOULD, not a MUST -- copy-paste will duplicate ids, and the loader should warn (a lint), not reject;
  - preserved across $ref expansion; carried on the wire (serve/export) so round-tripping tools see it.

Out of scope: any use of the id for matching. That is exactly the brittleness ids must not introduce.
