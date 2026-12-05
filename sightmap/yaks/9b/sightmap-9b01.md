---
id: sightmap-9b01
title: '''Schema reconciliation: decide stability / access / snapshots (bless as spec'
status: shorn
type: task
priority: 2
created: '2026-07-27T16:31:39Z'
tags:
- spec
- schema
- validate
---

properties (#75) and url (#76) closed part of the schema-vs-tooling schism (eval C8), but the Go loader still reads three field areas the JSON schema forbids (additionalProperties:false): view 'stability' (stub/deferred) + component 'stability' (uncertain/unstable) — validate.go already validates the enums; view 'access' (status open/blocked/needs-data + reason) — reachability for the reference capture account, feels Subtext-capture-specific; file+view 'snapshots' (named snapshot states: name/notes/url) — capture view-set metadata. DECISION needed per field (ties to f9b9's unknown-key policy): bless into the spec (add to schema.json + schema.md, like properties/url) vs. keep tooling-only under a reserved vendor-extension namespace. stability leans spec-worthy (authoring confidence); access/snapshots lean tooling. This GATES c5ad part 2: can't turn on unknown-field warnings until every blessed tooling field is in the schema, else warnings fire on stability/access/snapshots. Local until the bless-vs-namespace call is made.
