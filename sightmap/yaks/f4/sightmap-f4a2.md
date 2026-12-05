---
id: sightmap-f4a2
title: Hierarchical FieldDef/PayloadDef shape model (behavioral; likely a SEP)
status: hairy
type: feature
priority: 3
created: '2026-08-11T00:24:25Z'
tags:
- architecture
- spec
---

The most speculative / greenfield piece. `Request.Payload.Field` today is a flat
(name, type, description) expectation of payload shape; it should be a real
shape-definition model:

- `FieldDef` that can express HIERARCHY (nested payload shape), carrying
  name/type/description -- sibling in spirit to `ComponentDef` but nested inside
  `RequestDef` rather than a `ViewDef`.
- Extend the same shape-expectation model to HEADERS (not modeled at all today).
- Realize the symmetry: map a raw network object -> structured, typed result,
  exactly parallel to how a component snapshot maps the DOM. This is the "raw
  observed object -> structured result" throughline made concrete for requests.
- Distinct from request `PropertyDef`s (explicit value extraction) -- this is
  shape/expectation, they are extraction.

Touches normative payload semantics, so it likely rides as its own SEP, separate
from the structural PRs. Depends on the vocabulary consolidation (.3) but not the
engine collapse.

#### 2026-08-11T13:19:03Z

PEELED OUT of the c3a8 restructuring herd (2026-08-11): needs a SEP + team
discussion before implementation, so it does not belong in the structural PR
stack. Standalone now (was c3a8.6); depends on the model consolidation (c3a8.3,
shorn) being in place, which it is. Joel is removing it from the GH #189 issue
description. Revisit when the payload-shape SEP is picked up.