---
id: sightmap-b7e2
title: Runtime matching triad (lib boundary) — message + request-property matching
status: shorn
type: feature
priority: 2
created: '2026-08-10T20:56:22Z'
tags:
- runtime-evaluation
source: https://github.com/sightmap/sightmap/issues/226
---

Umbrella for the runtime/matching halves of the SEP-0005/0006 work, framed at the
**library boundary** — the surface a downstream consumer (FullStory/lidar,
internal SUBTEXT-480) calls directly, not the `sightmap` CLI devtools UI.

Context that reframed this (see the status review, 2026-08-10):

- **#47 closed at the lib boundary, not the UI.** `RequestsForURL` (route+method
  identity matching) landed and #47 is CLOSED/COMPLETED, but it has **zero
  non-test consumers** — the CLI `network list`/`get` were never wired to it.
  That's fine: subtext consumes the *library*, so the lib surface is the real
  deliverable. The same framing applies here — build the lib predicates, don't
  gate on CLI devtools enrichment.
- **#160** is the architecture that makes the lib a clean dependency (Corpus =
  pure data, Matcher = engine, wire IR). Core landed; only `fbba.5` (lean wire
  View) is on the consumption path, `fbba.7` (serve wire) is parked on extension
  coordination.

Two children, both "declaration+validation landed, evaluation is the gap":

1. **b7e2.1 — message runtime matching** (GH #170). Lighter than it first read:
   the record type + CDP derivation already exist in `go/browser/collector.go`.
   Remaining is the lib match predicate + the deferred multi-match MUST.
2. **b7e2.2 — request-property runtime extraction** (SEP-0005 runtime half).
   The genuinely-new work: apply `RequestProperty{source,field,pattern}` to a
   live req/rsp pair and return the named value. Untracked before now.

Message-first is the quick win (record type exists); request extraction is the
larger piece and the one that unlocks the SEP-0005/0007 "200 OK but body says
declined" story on the consumer side.

**Deliberately out of scope for this umbrella:** SEP-0007 signals *evaluation*.
Signals sit on top of both children, but whether we go down the signals path at
all is still under team discussion (PR #114 parked). Keep this umbrella to the
two entity-level runtime halves; fold signals in only if/when SEP-0007 is picked
up.

Tracked by GH #170, which was expanded (2026-08-10) from message-only to cover
**both** runtime halves (message matching + request-property extraction), keeping
it to one issue. Signals (SEP-0007) explicitly out of scope there. Both children
inherit this `source:` stamp.

---
▸ 2026-08-12 Herd grew two children after the "corpus-blind devtools" design

discussion (how to route the sightmap corpus into the `browser start` daemon):

- **b7e2.3** — corpus-aware daemon: annotate console (MessagesForRecord) +
  network-identity (RequestsForURL) in the devtools HANDLER, per-request corpus
  reload, collector stays a pure buffer. The CONSUMER slice that gives b7e2.1 and
  RequestsForURL a runtime home. First corpus-aware daemon step / down payment on
  [sightmap-85a4](/sightmap/yaks/85/sightmap-85a4.md).
- **b7e2.4** — eliminate the resulting double corpus load (daemon + component
  CLI); the corpus half of the 85a4 daemon-convergence. Latter step, parked.

This REFINES the umbrella's original "lib boundary, NOT CLI devtools enrichment"
framing: the lib predicates are still the deliverable subtext consumes, but Joel
opted to build the daemon annotation now anyway because (1) per-request corpus
reload is better for dev/testing, (2) it's a genuine down payment on 85a4 rather
than throwaway, and (3) it gives #198 a concrete consumer. Request work split
across b7e2.3 (identity) and b7e2.2 (property extraction, now layered on b7e2.3).

PR order picked: #198 (b7e2.1) -> b7e2.3 (annotation) -> b7e2.2 (property
extraction) -> b7e2.4 (double-load), stacked. SEP-0007 signals still out of scope.

---
▸ 2026-08-12 Herd grew b7e2.5 (with Joel): b7e2.2 split into the LIBRARY resolver

(b7e2.2, this fresh PR — pure, unit-tested, subtext-consumable) and the DEVTOOLS
HANDLER WIRING (b7e2.5 — collector header capture + lazy body fetch + property
annotation + live E2E). Same predicate-then-wiring shape as b7e2.1→b7e2.3.
Current child order: b7e2.1(done) → b7e2.3(done) → b7e2.2(lib resolver, active)
→ b7e2.5(handler wiring) → b7e2.4(double-load, parked). SEP-0007 signals still
out of scope.

---
▸ 2026-08-13 STATUS + RESCOPE against the new issue set (#160/#170/#205/#206).

Umbrella now spans THREE issues (was just #170): #170 is the original message+
request runtime pair, and #205/#206 are the sharpened record-faithfulness
successors filed after v0.22.0. Mapping:

LANDED (shorn, v0.21.0/v0.22.0):
- b7e2.1 — messages MessagesForRecord (#170 Part A). DONE.
- b7e2.3 — corpus-aware devtools annotation (identity: MessagesForRecord +
  RequestsForURL in the handler). DONE.

ACTIVE — the lib surface Subtext pulls (do these first):
- b7e2.2 → GH #205. Extend sightmap.Request with optional headers/bodies/timing +
  Header/Body types + RequestsForRecord(rec) []RequestMatch resolving properties[]
  (SEP-0005 runtime half). Pure lib, unit-tested. Design refined off the old
  RequestObservation sketch — see its log.
- b7e2.6 → GH #206 (NEW). Extend sightmap.Message with Stack []Frame + Frame;
  MessageDef stack-addressing properties[] (small SEP-0006 spec follow-on);
  stack matching/extraction. Lib + spec addendum in one PR.

FOLLOW (sightmap-CLI-internal, after the lib + capture land):
- 66f6 → GH #130. Capture side: collector retains rsp headers/bodies (for #205)
  and exception callFrames (for #206). Unblocks b7e2.5.
- b7e2.5 — devtools handler wiring: populate the record from capture, surface
  RequestsForRecord PropertyValues in `network list|get`. depends: b7e2.2 + 66f6.
- b7e2.4 — double corpus load convergence. Parked under 85a4.

#170 stays OPEN as the tracking pair (Part A done; Part B lib = #205/#206 not yet
landed). #160 (fbba) proposed for CLOSE — its architecture work is fully landed;
its forward Def/Record/Match symmetry is exactly #205/#206.

SEP-0007 signals eval STILL out of scope / parked (PR #114).

Priority order to shave: b7e2.2 (#205) → b7e2.6 (#206) → 66f6 (#130) → b7e2.5.

▸ 2026-08-13 PILE STATUS: the runtime-matching arc is fully implemented and stacked
(gh stack #209): #207(b7e2.2/#205 lib) → #208(b7e2.6/#206 lib+spec) → #211(66f6/#130
capture) → #212(b7e2.5 devtools wiring, E2E-verified). All green, in review. Only
b7e2.4 (double-load, parked under 85a4) remains in the herd + #130's WebSocket
residual (66f6). SEP-0007 signals still parked.

▸ 2026-08-13 SHEAR PASS. Lib-boundary deliverable (the surface Subtext pulls) is
COMPLETE and released:
- b7e2.2 (#207, req-property runtime + record extension) → SHORN, v0.23.0.
- b7e2.6 (#208, message stack matching/extraction) → SHORN, v0.23.0.
- b7e2.7 (#214, MatchChain chain-matching entry point) → SHORN, v0.24.0.
That closes both lib halves #170 tracks (Part A messages + Part B request
properties), plus the chain API. #205/#206 (record-faithfulness successors)
already CLOSED. #170 is now closeable at its stated lib boundary — its remaining
in-flight items are explicitly OUT of its "not CLI devtools enrichment" scope.

STILL IN FLIGHT (CLI-internal, in review, gh stack #209):
- b7e2.5 (#212) devtools property annotation — awaiting review.
- 66f6 (#211) collector capture (headers/duration/stack + eager bodies) —
  awaiting review; #130 residual after it = WebSocket visibility only.

PARKED: b7e2.4 (double corpus-load, under 85a4); SEP-0007 signals eval (#114/#159).
Umbrella stays in shaving until b7e2.5 lands; then umbrella → shorn.

---
▸ 2026-08-16 ISSUE/STATUS MAINTENANCE. #170 (the single upstream) is CLOSED and

correct — its lib-boundary scope (message + request-property runtime matching +
chain API) shipped: b7e2.1/.2/.6/.7 shorn (v0.23.0/v0.24.0). The three remaining
unshorn children each have a home, and NONE belongs back under the closed #170:
- b7e2.5 (devtools property annotation) → PR #212 (OPEN). CLI-internal, explicitly
  OUT of #170's "not CLI devtools enrichment" scope. Tracked by the PR; just needs
  to land — no separate upstream issue needed.
- b7e2.4 (double corpus-load convergence) → parked under [sightmap-85a4](/sightmap/yaks/85/sightmap-85a4.md) (daemon
  convergence); belongs to that effort. Reparent under 85a4 when 85a4 is picked up.
- b7e2.8 (Message defs can't carry tags: — SEP-0004 addendum + lib) → NOT covered
  by #170; a distinct spec+lib gap with NO upstream issue. This is the one
  remainder that NEEDS its own new issue.
So: #170 stays closed; b7e2.5 rides #212; b7e2.4 rides 85a4; file a fresh issue
for b7e2.8 only.

▸ 2026-08-16 ISSUES FILED (hygiene pass with Joel). Each unshorn child now has an
explicit upstream home:
- b7e2.5 → #227 (new; PR #212 now Closes #227).
- b7e2.8 → #228 (new; SEP-0004 message-tags addendum + lib).
- b7e2.4 → stays under 85a4 (no new issue).
Plus split the old omnibus #130: it is now WebSocket-visibility ONLY; the HTTP
response header/body retention+surfacing half (which b7e2 needs, via 66f6/b7e2.5)
moved to #226. 66f6 re-sourced #130→#226; PR #212 references #226 (partial) and
leaves #130 (WS) open. b7e2 wraps up when #211+#212 land (delivering #226's bulk)
— WS (#130) is explicitly out of b7e2's scope.

▸ 2026-08-16 #226 IMPLEMENTED (PR #229, stacked on #212): serve the retained
req/rsp body (fixes the "body no longer available"/broken-pipe on `network get`)
+ surface captured headers. So b7e2's entire HTTP header/body dependency is now
implemented across #211 (capture) + #212 (eager retain + devtools annotation) +
#229 (serve + surface). Once those three land, b7e2's runtime-matching + request-
property story is complete end-to-end; the only remaining unshorn children are
b7e2.4 (parked under 85a4) and b7e2.8 (#228, message tags — additive). Header
surfacing live-verified; retained-body serving unit-tested (live re-confirm
pending a session).

---
▸ 2026-08-18T15:13:01Z

Shorn: lib-boundary runtime-matching deliverable complete + released (b7e2.1/.2/.6/.7 shorn v0.23/v0.24; #170 closed). Final gate b7e2.5 (devtools annotation, #227) landed. b7e2.4 reparented to 85a4; b7e2.8 (#228, message tags) is a separate top-level backlog item.
