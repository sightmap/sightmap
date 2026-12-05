---
id: sightmap-fbba.4
title: Expose RequestsForURL(url) (route glob + method) -- unblocks downstream network
status: shorn
type: task
priority: 2
created: '2026-08-03T20:39:20Z'
parent: sightmap-fbba
---

Mirror ComponentsForURL/ViewForURL with a requests query (route glob + optional method). Consumer-critical: this is what unblocks mn network-signal enrichment (SUBTEXT-419). Overlaps GH #47 (requests not consumed) and [sightmap-87ff](/sightmap/yaks/87/sightmap-87ff.md) (model requests in corpus).

#### 2026-08-03T21:21:49Z

Starting here: purely additive, unblocks the downstream consumer (SUBTEXT-419), closes GH #47, low collision risk. Findings from reading the code: (1) requests: is UNMODELED -- nothing in loader.go/corpus.go/match parses it (the earlier 'library validates requestFields' note was stale). But the unknown-field checker + schema.json ALREADY know requests/request/response/fields (unknownfields.go walkRequest), so this is purely closing the loader+corpus gap. (2) requestFields omits tags though schema.md lists request tags -- a schema.md-vs-schema.json divergence; NOT fixing here (see [sightmap-f9b9](/sightmap/yaks/f9/sightmap-f9b9.md)). (3) Route machinery already handles :param, trailing-slash, and most-specific views; MatchRoute reused as-is. Plan: add RequestDef/Payload/Field runtime types + Corpus.Requests + View.Requests + Corpus.RequestsForURL(url, method) [all-matches-apply per spec] + loader parsing + tests. This also advances [sightmap-87ff](/sightmap/yaks/87/sightmap-87ff.md) (its corpus-modeling half).

#### 2026-08-03T21:26:04Z

DONE (code, green). Modeled requests: + query surface in go/sightmap. NEW request.go: RequestDef{Name,Route,Method,Description,Source,Request/Response *Payload,Headers,Memory} + Payload/Field + Corpus.RequestsForURL(requestURL, method) -- reuses MatchRoute (handles :param, trailing slash, ** globstar); all-matches-apply per spec (globals first, then view-scoped); method optional + case-insensitive; query/fragment ignored. corpus.go: Corpus.Requests + View.Requests. loader.go: rawRequest/rawPayload/rawField, parse file-root + view-scoped requests:, toRequestDefs/toPayload, missing-name/missing-route diagnostics. Tests: request_test.go (external RequestsForURL table) + request_load_test.go (internal loadDir parse). gofmt clean; go build ./... + vet + test ./... all PASS. Out of scope: devtools/network enrichment consuming this ([sightmap-87ff](/sightmap/yaks/87/sightmap-87ff.md)); schema.md-vs-json request 'tags' divergence ([sightmap-f9b9](/sightmap/yaks/f9/sightmap-f9b9.md)). Uncommitted -- Joel owns PR/changeset/DCO + issue hygiene (#47/#87ff). Unblocks mn SUBTEXT-419 once released.