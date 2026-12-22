---
id: sightmap-66f6
title: 'Network collector: WebSocket traffic is invisible'
status: hairy
type: bug
priority: 2
created: '2026-07-31T21:46:33Z'
tags:
- network
- devtools
- collector
source: https://github.com/sightmap/sightmap/issues/226
---

Network collector gaps (GH #130): (1) WebSocket traffic invisible; (2) response
headers + body not retained (lazy getResponseBody only); (3) exception
stackTrace.callFrames received but dropped.

---
▸ 2026-08-13 This is now the CAPTURE-SIDE prerequisite for the record-faithfulness

pair:
- #205 ([sightmap-b7e2.2](/sightmap/yaks/b7/sightmap-b7e2.2.md)): retain req/rsp headers + bodies so a populated
  sightmap.Request can carry ReqHeaders/RspHeaders/ReqBody/RspBody for
  RequestsForRecord property extraction.
- #206 ([sightmap-b7e2.6](/sightmap/yaks/b7/sightmap-b7e2.6.md)): retain Runtime.exceptionThrown callFrames so
  Message.Stack []Frame is populated for stack matching/extraction.
The LIB record+matcher work (#205/#206) does NOT depend on this — those types are
optional and Subtext populates them from its OWN capture. This yak
unblocks the sightmap CLI's own devtools wiring (b7e2.5) and the dogfooding path.
So: land #205/#206 lib first (unblocks Subtext); this capture work + b7e2.5 wiring
follow for the CLI. Bodies/headers and stack frames can be separate PRs or one.

---
▸ 2026-08-13 PR #211 up (feat/collector-capture-headers-stack), STACKED on #208

(gh stack #209: #207→#208→#211). Delivers the RECORD-FAITHFULNESS capture slice
of #130: collector now populates Request.ReqHeaders/RspHeaders (from CDP
requestWillBeSent/responseReceived headers, no extra round-trip), Request.DurationMs
(applyResponse latency), and Message.Stack (from exceptionThrown callFrames,
throwing-frame-first, 0-based line/col as *int so captured-0 ≠ absent).
parseResponse refactored to a responseInfo struct. Bodies stay LAZY (existing
ResponseBody/RequestBody fetchers). CLI render unchanged (text lines, not raw
record). Unit-tested incl. captured-zero-line case. changeset (patch).

STILL OPEN under #130 (NOT in this PR): (1) WebSocket traffic invisible;
(2) eager body retention (bodies remain lazy — getResponseBody can miss evicted
responses). Those two are the residual #130; the record-faithfulness half that
unblocks #205/#206 extraction is done. Next: b7e2.5 (handler wiring — fetch
bodies on demand, assemble full record, call RequestsForRecord/MessagesForRecord,
render extracted name=value pairs).

▸ 2026-08-13 UPDATE: eager response/request body retention landed in #212 (b7e2.5)
— XHR/Fetch bodies now retained on the record (resp via loadingFinished goroutine,
req inline). So #130 residual is now WebSocket visibility ONLY. Keep hairy for WS.

▸ 2026-08-16 #226 (the HTTP header/body slice split out of the old omnibus #130)
CLOSED by PR #229: `Collector.ResponseBody`/`RequestBody` now SERVE the retained
body (were re-fetching via getResponseBody and failing on eviction — the observed
"body no longer available" / broken pipe), and `network get` now SURFACES the
captured req/rsp headers. So the HTTP header/body story is complete across
#211 (capture) + #212 (eager retain) + #229 (serve retained + surface). This yak
(source #226) is effectively shorn once #229 lands. WebSocket visibility (#130)
remains the only residual — keep hairy for WS.

---
▸ 2026-12-22T21:53:08Z [yak-tidy-2212]

Narrowed: response headers and bodies are done (#211, #212, #229; GitHub #226 closed). Only WebSocket visibility remains.
