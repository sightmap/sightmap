---
id: sightmap-c3a8.5
title: Structured PropertyValue output model (behavioral)
status: shorn
type: feature
priority: 3
created: '2026-08-11T00:24:25Z'
parent: sightmap-c3a8
depends_on:
- sightmap-c3a8.4
tags:
- architecture
- property-model
---

First behavioral change on the clean base. Today `observe.Page` returns property
extraction as `map[string]map[string]string` (nodeID -> propName -> value) --
untyped and awkward.

- Introduce a shared, structured `PropertyValue` output: the extraction *specs*
  differ per entity (`ComponentPropertyDef` vs `RequestPropertyDef`) but the
  *output* converges to one type, with real parsing/typing facilities (not raw
  strings) that consumers can work with generally.
- Fold property outputs INTO the `*Match` results (`ComponentMatch`,
  `RequestMatch`) rather than the separate side-map `observe` keeps today, so a
  match carries its own extracted values consistently.
- Library facilities for working with property outputs generally (typed access,
  structured parsing/type-matching).

Behavioral, so it sequences after the structural PRs. Relates to the deferred
`transform`-vocab rethink ([sightmap-8b0a](/sightmap/yaks/8b/sightmap-8b0a.md)) -- a cleaner output model is the
natural place to reconsider transforms vs pattern capture groups.

#### 2026-08-11T13:19:03Z

DONE (branch refactor/property-value, PR #196 stacked on #195, green): structured
PropertyValue output. sightmap.PropertyValue{Name,Value} + typed accessors
(String/Int/Float/Bool); ComponentMatch.Properties []PropertyValue (def order) +
Property(name) lookup. ExtractProperties folds into matches; observe.Result.Props
REMOVED. Renderer reads c.Match.Properties (dropped FormatOpts.PropValues);
snapshot JSON reads matches[node].Properties (same "props":{name:value} wire).
compquery keeps its legacy node-id map, derived from matches at the call site.
Transforms untouched (rethink stays 8b0a). build/vet/test + conformance +
examples + gofmt green. Shearing.