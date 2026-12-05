---
id: sightmap-c8f7
title: 'SEP-0010 spec: schema.md, schema.json, examples, conformance'
status: shorn
type: hairy
priority: 2
created: '2026-08-28T03:36:07Z'
parent: sightmap-3b7f
tags:
- sightmap
- sep-0010
- spec
---

Rewrite the component-properties section of spec/v1/schema.md to the four-mode grammar (text, attr=NAME, PATH.prop, exists:PATH); remove the transform table and the live-DOM MUST-omit clause; state offline resolution over the complete unfiltered tree, descend-only, first-match, silent omission. Drop transform from componentProperty in spec/v1/sightmap.schema.json (keep extract as string minLength 1; grammar is SDK-validated, not JSON-Schema-validated). Rewrite conformance fixture 014-component-properties.fixture and any spec/v1/examples using old modes. Add a Superseded-by pointer to SEP-0003 front matter once 0010 is Accepted. DOUBLE-CHECK: schema-validate of all examples + conformance passes; docs schema page regenerates (docs/ sync check); no lingering inner_text/text_only/inner_html/transform anywhere in spec.

#### 2026-08-28T13:43:56Z

PR #285 open (branch sep-0010-spec). Done: schema.md four-mode grammar rewrite (transform table + live-DOM MUST-omit clause removed); schema.json drops componentProperty.transform + narrows extract; transform vocabulary relocated to a Transforms subsection under request properties (request/message link to it); conformance fixture 014 rewritten to new grammar (child promotion); SEP-0003 marked superseded-in-part; docs/reference/schema.md regenerated. Verified: go test ./sightmap ./match -count=1 green (incl spec-conformance + schema tests); no old-mode refs remain in spec or docs. No changeset (package ships bin/README/skills only; no runtime behavior change). NOTE for closeout: grammar is NOT yet enforced by validate (that is yak 3d10 checkComponentProperties) so fixture 014 passes today only because unknown extract strings are still accepted.

#### 2026-08-28T15:55:51Z

PR #285 rescoped: in addition to the tree-closed component grammar, it now also removes transform from ALL property types in the spec (schema.json requestProperty/messageProperty, schema.md rows + Transforms subsection + message-eval ref, SEP-0005/0006 amended notes, SEP-0010 scope broadened). Verified green; docs regenerated.