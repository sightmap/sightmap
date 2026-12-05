---
id: sightmap-eccb
title: 'SEP-0010: retire live JS extractor + remove transform (all property types)'
status: shorn
type: hairy
priority: 3
created: '2026-08-28T03:36:07Z'
parent: sightmap-3b7f
depends_on:
- sightmap-3d10
tags:
- sightmap
- sep-0010
- library
- cli
---

After the offline extractor lands, remove the live-DOM path: delete or reduce observe.ExtractProperties and observe/properties.js (the CDP eval pass) so the live snapshot path builds tree, matches, then runs the offline extractor. Drop component transform plumbing but KEEP ApplyTransform in go/sightmap/property.go (still used by request/message extractors). Reconcile render.mergedProps. Audit and update the browser extension extractors go/cmd/sightmap/extension/content.js and resolver.js (part of the old four-way sync) and the CLI snapshot display. DOUBLE-CHECK: sightmap snapshot and the browser daemon still surface properties (now accessible name, not live textContent) and that semantics change is acceptable; deepquery.js has no orphaned consumers; no build references to deleted symbols; request/message property extraction untouched.

#### 2026-08-28T15:55:50Z

SCOPE EXPANDED: SEP-0010 now removes transform from component, request, AND message properties (spec side done in PR #285). Go work here must: delete ApplyTransform (go/sightmap/property.go); drop Transform from RequestPropertyDef and MessagePropertyDef; remove the ApplyTransform calls in request_extract.go and message_extract.go; drop transform from the unknownfields.go key sets (propertyFields, requestPropertyFields, messagePropertyFields) so a stray transform: now warns unknown-field; sweep loader.go and stats.go; and update request/message extractor tests. Plus the original component work: retire observe.ExtractProperties + observe/properties.js and the extension content.js/resolver.js extractors. DOUBLE-CHECK: no dangling ApplyTransform refs; request/message extraction still resolves source/field/pattern; component snapshot properties now come from the offline extractor (accessible name, not live textContent); changeset added (shipped behavior change).

#### 2026-08-28T16:40:19Z

PR #287 open (branch sep-0010-retire-live, stacked on #286). DONE: deleted observe.ExtractProperties + properties.js (+JS test); observe.Page dropped ExtractProps; snapshot/query/bounds now read offline-resolved properties (extractQueryProperties collapsed to queryPropertyValues projection, dropped ctx/conn/matcher/pageURL). Removed request/message transform: deleted ApplyTransform (property.go), Transform struct+raw fields, extractor calls, unknownfields entries. Net -571 lines. go test ./... + gofmt + vet clean. OPEN DECISION for the user: the embedded DevTools extension (extension/content.js, resolver.js) has its own in-page extractProperties on the DEAD grammar (inner_text/text_only/inner_html/CSS-subselector/transforms/match:). It is a separate surface (no Go matcher access) so deletion removes panel property display; a proper fix ports tree-closed resolution into the extension. Left out of #287; needs a call: nuke vs dedicated follow-up yak.