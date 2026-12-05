---
id: sightmap-b7e2.2
title: Extract request properties from live traffic at runtime (SEP-0005 runtime half)
status: shorn
type: feature
priority: 2
created: '2026-08-10T20:56:22Z'
parent: sightmap-b7e2
depends_on:
- sightmap-b7e2.3
tags:
- runtime-evaluation
source: https://github.com/sightmap/sightmap/issues/205
---

The runtime half of SEP-0005. Declaration + validation landed in #112
(`RequestProperty{source, field, pattern, transform}` on `RequestDef`,
`validate_request.go`, the `request-property-*` diagnostics), but **nothing
applies a declared property to live traffic and returns the value**. The only
extraction primitive in the lib is `ApplyTransform` (`go/sightmap/property.go`) —
there is no function that takes a captured request/response and a
`RequestProperty` and resolves `source` → `field` → optional `pattern` into the
named value.

This is the direct request analogue of `RequestsForURL`: that predicate answers
"which `RequestDef` does this live request match" (route + method identity);
this answers "what does this endpoint's traffic actually *say*" (the extracted
content), which identity matching alone can't distinguish (both
`checkout.payment.declined` and `.approved` are `200 OK` on the same route).

Scope for the extraction half:

1. **A live req/rsp record type** (or reuse the collector's `NetworkEntry` — it
   already buffers req/rsp headers + bodies; confirm bodies are retained, cf. the
   lazy-`getResponseBody` limitation noted in the old #47 yak). Belongs in
   `go/sightmap` alongside `RequestDef`/`RequestsForURL`, not `go/match` (that's
   DOM/NFA machinery; request extraction is flat field/regex work).
2. **The resolver.** For a matched `RequestDef`, walk each `properties[]`:
   resolve the `source` enum (`req.body`/`rsp.body`/`req.headers`/`rsp.headers`)
   to the raw target, apply `field` (JSON dot-path for `*.body`; header name for
   `*.headers`), then optional `pattern` (RE2; capture group 1 else full match),
   then `transform`. Honor the reserved identity names (`status`/`method`/
   `duration`) that need no `properties:` declaration. Silent omission on
   non-resolution, per the SEP.
3. **The reserved `value` name / component-property parity.** Keep behavior
   aligned with the DOM `properties:` extraction the snapshot/extension scripts
   already do (`ApplyTransform` is deliberately mirrored in four places — keep
   any new regex/transform handling consistent).

Adjacent, not blocking: `sightmap-8b0a` (rethink/retire the `transform` enum in
favor of `pattern` capture groups — Joel wants `transform` gone "soon"). Build
the resolver so dropping `transform` later is a deletion, not a rewrite.

Not started. No lib blockers (the corpus types + `RequestsForURL` exist).
Tracked by GH #170 (expanded 2026-08-10 to cover both runtime halves), inherited
via the umbrella's `source:`. Parent: [sightmap-b7e2](/sightmap/yaks/b7/sightmap-b7e2.md).

---
▸ 2026-08-11 REASSESSED atop the c3a8 restructuring stack (#193-196). MODERATE.

OUTPUT side now FREE: PropertyValue + ComponentMatch.Properties landed (#196), so a
RequestMatch mirrors ComponentMatch and extracted values have a typed home; identity
match (Corpus.RequestsForURL) already exists; observe.ExtractProperties + ApplyTransform
are close templates. Two real pieces remain:
1. INPUT MODEL GAP: the lifted sightmap.Request carries method/url/status/... but NO
   headers and NO body. Extraction sources are req.body/rsp.body/req.headers/rsp.headers
   -- none present. Bodies are fetched lazily by the collector (ResponseBody/RequestBody);
   headers aren't modeled at all. So this task must get req/rsp headers+bodies to the
   resolver (data-model addition + collector wiring). This is the bulk of what's left.
2. RESOLVER: apply RequestPropertyDef{source->field->pattern(RE2 grp1)->transform} to a
   request/response -> PropertyValue, honoring reserved identity names status/method/
   duration. Mirrors the component ExtractProperties.
Family-B flat matching = Corpus methods in sightmap, NOT the match NFA. Related deferred
gap: URL path/query extraction ([sightmap-a9f3](/sightmap/yaks/a9/sightmap-a9f3.md) / #187).

---
▸ 2026-08-12 SPLIT around the daemon-annotation slice (b7e2.3). Request work is now

two layers: (a) request IDENTITY annotation (RequestsForURL, no bodies) ships in
b7e2.3's corpus-aware daemon handler; (b) THIS yak is the PROPERTY resolver +
input-model gap (req/rsp headers+bodies to the resolver) — it EXTENDS b7e2.3's
same handler annotation with extracted PropertyValues once bodies are plumbed
through. So b7e2.2 now depends on b7e2.3 landing first (shared handler + wire
format), and its own bulk is still the headers/bodies input-model + the
source->field->pattern->transform resolver. URL path/query extraction gap stays
[sightmap-a9f3](/sightmap/yaks/a9/sightmap-a9f3.md) / #187.

---
▸ 2026-08-12 SCOPE SPLIT confirmed with Joel. This yak is now the LIBRARY

resolver ONLY; the devtools handler wiring is peeled off into a sibling
([sightmap-b7e2.5](/sightmap/yaks/b7/sightmap-b7e2.5.md)), mirroring how b7e2.1 (predicate) preceded b7e2.3 (handler
wiring). Rationale: one concern per PR; the lib surface is the real deliverable
subtext consumes; handler wiring drags in a browser-coupled concern (collector
header capture + per-request lazy body fetch + the flagged initial-nav capture
race + live E2E) with no unit-test path.

THIS PR (fresh, off main):
- RequestObservation: extraction-time record carrying req/rsp headers + bodies +
  Duration, embedding the lean sightmap.Request identity. Distinct from Request
  (which stays lean/wire-friendly, bodies lazy).
- (*RequestDef).ExtractProperties(obs) []PropertyValue — the pure per-def
  resolver: source->field(JSON dot-path for *.body incl. numeric array index;
  case-insensitive header-name lookup for *.headers)->pattern(RE2, group1 else
  full, applied to what field resolved or raw source text when field absent)->
  transform. Silent omission per SEP-0005. Reserved names (status/method/
  duration) do NOT complicate this — they're a signals(SEP-0007, parked) concern;
  shadowing is uniform (validation already warns).
- RequestMatch (mirrors ComponentMatch/MessageMatch) + Corpus.RequestsForObservation
  (delegates to RequestsForURL for identity — ONE identity path — then extracts).
- Exhaustive Go unit tests (runtime extraction is NOT conformance-fixture-testable
  — needs live traffic). + changeset. No browser dependency.

---
▸ 2026-08-13 REHOMED to GH #205 + design REFINED (supersedes the RequestObservation

sketch above). Joel filed #205 as the sharper successor to #170's Part B and, per
the #160 Def/Record/Match/properties organizing principle, the design is now:

NOT a separate RequestObservation type. Instead EXTEND the canonical
sightmap.Request record with optional (omitempty) fields — a lazy/live producer
omits the expensive ones (matching degrades to "property absent"); a full-capture
producer populates them:
    Request{ ...existing (Index,Tab,Method,URL,Status,StatusText,ResourceType,Ts)...
        DurationMs int64
        ReqHeaders []Header   // ordered, duplicate-preserving; case-insensitive lookup
        RspHeaders []Header
        ReqBody    *Body
        RspBody    *Body
    }
    Header{ Name, Value string }
    Body{ Content string; Size int; ContentType string; Truncated bool }
  - raw Content + ContentType; matcher parses JSON at match time (keep parsing OUT
    of the record). Truncated/Size let a matcher tell "absent" from "absent because
    truncated".

Matcher name is RequestsForRecord(rec Request) []RequestMatch — identity
(delegates to RequestsForURL) + resolves properties[] into RequestMatch (mirrors
ComponentMatch/MessageMatch, carries Properties []PropertyValue). NOT
RequestsForObservation. The per-def resolver body is unchanged in spirit:
source->field(JSON dot-path incl. numeric array index for *.body; case-insensitive
header lookup for *.headers)->pattern(RE2 grp1 else full)->transform(ApplyTransform,
gaining its first real caller). Silent omission per SEP-0005.

Pure lib, unit-tested, changeset. NO browser dependency — this is exactly the
surface Subtext pulls. Capture side (populating headers/bodies from live CDP) is
#130 / [sightmap-66f6](/sightmap/yaks/66/sightmap-66f6.md); devtools wiring is b7e2.5. source: now #205.

---
▸ 2026-08-13 PR #207 up (feat/request-record-extraction, off main), closes #205.

Extended sightmap.Request (records.go) with optional DurationMs/ReqHeaders/
RspHeaders/ReqBody/RspBody (all omitempty; lean-wire regression test) + Header/
Body types. New request_extract.go: RequestMatch (mirrors ComponentMatch:
Name/Memory/Tags/Properties), Corpus.RequestsForRecord (delegates to
RequestsForURL for identity, then resolves), (*RequestDef).ExtractProperties, and
the source->field(JSON dot-path incl. numeric array idx / case-insensitive header
join)->pattern(RE2 grp1 else full, or raw-body scan when field absent)->transform
resolver. ApplyTransform gains its first non-test caller (dissolves the #160 dead-
mirror concern). Silent omission throughout. Pure lib, exhaustive unit tests, no
browser dep, changeset (minor). Shear on merge. Next: b7e2.6 (#206).

---
▸ 2026-08-13 SHORN — PR #207 merged (v0.23.0). RequestsForRecord + Header/Body record extension + request_extract resolver all landed.
