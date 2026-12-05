---
id: sightmap-b7e2.5
title: Wire request-property extraction into the devtools handler (collector headers
status: shorn
type: feature
priority: 3
created: '2026-08-12T20:00:00Z'
parent: sightmap-b7e2
depends_on:
- sightmap-b7e2.2
- sightmap-b7e2.3
- sightmap-66f6
tags:
- runtime-evaluation
source: https://github.com/sightmap/sightmap/issues/227
---

The consumer slice that gives b7e2.2's request-property resolver a runtime home
in the `browser start` daemon — the request-PROPERTY analogue of b7e2.3's
request-IDENTITY annotation. Peeled off b7e2.2 (2026-08-12, with Joel) so the lib
resolver lands as one pure, unit-tested concern and this browser-coupled wiring
is its own PR, exactly as b7e2.1 (predicate) preceded b7e2.3 (handler wiring).

## The gap this closes

b7e2.3 annotates network entries with matched RequestDef NAMES (identity only —
RequestsForURL, no bodies). b7e2.2 adds the resolver (RequestObservation +
RequestDef.ExtractProperties + Corpus.RequestsForObservation) but with zero
non-test consumers. This wires the resolver into the same devtools handler so
`sightmap network list|get` surface extracted PropertyValues, not just names.

## Scope

1. **Collector captures headers.** The CDP events the collector already parses
   carry them: `Network.requestWillBeSent` → `request.headers`,
   `Network.responseReceived` → `response.headers`. Extend parseRequest/
   parseResponse + the networkRecord to retain req/rsp header maps. Cheap; no new
   round-trips. Keep them OFF the lean wire sightmap.Request (unexported/adjacent,
   like requestID/conn) so the wire record stays identity-only.
2. **Handler builds the observation + lazy-fetches bodies.** For each matched def
   that declares properties, assemble a RequestObservation: identity + captured
   headers + bodies via the existing lazy ResponseBody/RequestBody fetchers
   (already wired for /devtools/network/body). Per-request CDP cost + timeouts;
   graceful-degrade to no properties when a body isn't available (the SEP's silent
   omission — bodies depend on capture/privacy, and note the flagged initial-nav
   capture race where early responses aren't retained).
3. **Annotate + render.** Extend networkEntry's annotation (b7e2.3's matchSlot
   list line + `network get` detail) to show extracted `name=value` pairs, styled
   like the component snapshot's `[Card price="$10"]`.
4. **Live E2E** on a test corpus (vividseats/homedepot/zapier .sightmap) — the
   "200 OK but body says declined" story end-to-end.

## Notes

- Only fetch bodies for requests that actually matched a def WITH properties —
  don't pay the round-trip for unannotated traffic.
- Layers onto b7e2.3's per-request corpus reload + handler annotation; no new
  daemon-lifecycle work (that's 85a4).
- Parent: [sightmap-b7e2](/sightmap/yaks/b7/sightmap-b7e2.md). Stacks on / lands after b7e2.2.

---
▸ 2026-08-13 RECONCILE with #205's record model. The "gap this closes" text above

refers to a RequestObservation type — SUPERSEDED. #205 extends the canonical
sightmap.Request with optional headers/bodies/timing, so the record the handler
builds IS a populated Request, and the matcher is RequestsForRecord (not
RequestsForObservation). Scope item 1 ("keep headers OFF the wire Request") is
also superseded: headers/bodies now live ON Request as omitempty fields — a lazy
producer just leaves them nil. So this yak becomes: the collector (b7e2.5 or the
#130/66f6 capture work) POPULATES Request.ReqHeaders/RspHeaders/ReqBody/RspBody,
and the handler calls RequestsForRecord to surface extracted PropertyValues.
Capture of response headers/bodies is #130 ([sightmap-66f6](/sightmap/yaks/66/sightmap-66f6.md)) — b7e2.5 depends on
that landing to have anything to populate. depends_on now: b7e2.2 (#205 lib) +
66f6 (#130 capture).

---
▸ 2026-08-13 PR #212 up (feat/devtools-property-annotation), STACKED on #211

(gh stack #209: #207→#208→#211→#212). E2E VERIFIED (headless Chrome, local
fixture): network list showed `GET /pay.json → 200 OK (Fetch) {outcome=declined,
amount=42}` and console showed `exception ... {origin_fn=boomTrigger}` — the
200-OK-body-says-declined + stack-extraction stories, live.

DESIGN CHANGE (Joel): drop the lazy/handler-coupled body fetch — EAGERLY RETAIN
bodies in the collector ("memory isn't a concern here, keep it simple"). So:
- request bodies inline from requestWillBeSent.postData (no round-trip);
- response bodies fetched on Network.loadingFinished in a goroutine OFF the drain
  loop (a getResponseBody there would stall the cap-8 channels), gated to
  XHR/Fetch (don't pull image/font/CSS bytes).
This made the handler side trivial: annotateNetwork just switched RequestsForURL
→ RequestsForRecord over now-complete records; annotateConsole already had
MessageMatch.Properties from #208. Render: trailing {name=value} on list lines
(classification [match] leads, content trails, like snapshot [Comp attr=val]) +
Properties: block in get detail. Both approved by Joel as a starting point.
No separate header-vs-body split needed. changeset (minor). Shear on merge.

Residual #130: WebSocket visibility only (bodies now retained). 66f6 stays hairy
for that.

---
▸ 2026-08-18T15:13:00Z

Shorn: devtools property annotation landed (issue #227 closed COMPLETED; commits c829831 + c22792c on main via PRs #212/#229). Eager body retention + RequestsForRecord/annotateConsole wiring shipped.
