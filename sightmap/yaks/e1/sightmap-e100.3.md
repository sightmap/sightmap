---
id: sightmap-e100.3
title: Import formal spec
status: shorn
type: feature
priority: 1
created: '2026-07-22T14:15:00Z'
parent: sightmap-e100
depends_on:
- sightmap-e100.2
tags:
- merge
- spec
---

Commit 2. Top-level normative `spec/`:

- `spec/v1/` (schema.md, sightmap.schema.json, config.schema.json, examples/)
- `spec/seps/` (0000-template, 0001, 0002 final, 0003 draft on main, README)
- `spec/conformance/` (language-agnostic spec-semantics fixtures, *.fixture)
- `spec/README.md`, `spec/VERSIONING.md`
- Keep the ajv schema-validate script (validates JSON-Schema contract Go doesn't check yet)
  — scrub stale SDK/tooling prose in spec README.
- Drop spec/CHANGELOG.md. Scrub `repo-conventions.md` `check-conventions` claim. Nuke sdk-design.md.

---
shorn 2026-07-22 (commit 25cabff): Imported spec/ (v1 schema+json+config+examples, seps
0001/0002/0003-draft+README, conformance fixtures, VERSIONING, README, CONVENTIONS.md,
validate-sightmap.mjs + standalone package.json). Fixed $id/URLs -> sightmap/sightmap,
de-nested relative links, scrubbed removed-JS-ecosystem refs (sdk-design links, react/mcp
narrative, check-conventions reframed). Dropped CHANGELOG/sdk-design/superpowers/proposals.
SEP-body JS-ecosystem rollout refs left faithful + flagged on e100.9. Validator not executed
locally (no deps); fixtures byte-identical to previously-green spec CI, only schema-path changed.
