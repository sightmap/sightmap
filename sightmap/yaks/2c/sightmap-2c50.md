---
id: sightmap-2c50
title: 'Accept properties: into spec v1 (SEP) + reconcile schema/conformance'
status: shorn
type: feature
priority: 1
created: '2026-07-26T15:26:33Z'
tags:
- spec
- schema
- properties
- sep
source: https://github.com/sightmap/sightmap/issues/52
---

DECISION (accepted pre-launch): promote the 'properties:' extension into spec v1 for a v0 launch, rather than leaving it a draft extension the docs' own ajv/conformance check rejects. The CLI already parses+renders properties and extracts values (observe/properties.go) — this is mostly SPEC work, not new CLI implementation: (1) write/accept the SEP under spec/seps/; (2) add 'properties' to spec/v1/sightmap.schema.json (component-level) and update spec/v1/schema.md + docs (drop the 'draft extension outside v1' caveats); (3) add a conformance fixture so spec/scripts/validate-sightmap.mjs accepts it; (4) drop the CLI's 'properties is a draft extension' warning. OPEN SUB-QUESTION (do NOT bundle): Top Five also ships a 'macros.yaml' (Subtext's recorded-flow extension) which the schema likewise rejects. Decide separately whether the v1 schema should relax additionalProperties to permit a vendor-extension namespace (e.g. reserved prefix) so downstream extensions like macros don't fail conformance — vs. keeping macros Subtext-proprietary/out of the open spec. Pulled out of [sightmap-f9b9](/sightmap/yaks/f9/sightmap-f9b9.md) for its own tracking. Origin: Chip's eval (C19).

#### 2026-07-26T16:16:45Z

Joel: land this ASAP. Reframing — 'properties' is NOT just analytics/session-review metadata; it turned out to be a core COMPONENT-DISAMBIGUATION + TARGETING primitive. Hoisting a property from a structured sub-element / parsed value / attribute and making it queryable+targetable in ACTIONS (e.g. click 'ListCard[title="Test Shows"]', fill 'FormField#0', WorkItemRow[key=...]) was the single highest-value capability in BOTH evals — it's how an agent acts on 'the Test Shows card' among N identical cards. That elevates properties from 'nice extraction' to a targeting substrate the query language depends on, and is the strongest reason to bump this to P1 and land the SEP before macros (which will reference property-based identity in trajectories).