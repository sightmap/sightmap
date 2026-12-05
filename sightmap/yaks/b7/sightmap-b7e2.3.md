---
id: sightmap-b7e2.3
title: Corpus-aware daemon — annotate devtools console+network with corpus matches
status: shorn
type: feature
priority: 2
created: '2026-08-12T01:21:17Z'
parent: sightmap-b7e2
depends_on:
- sightmap-b7e2.1
tags:
- runtime-evaluation
---

The consumer slice that gives b7e2.1 (and the already-landed RequestsForURL) a
runtime home, AND the first corpus-aware step for the daemon — a deliberate down
payment on [sightmap-85a4](/sightmap/yaks/85/sightmap-85a4.md) (daemon owns the CDP + becomes the single owner the CLI/MCP
are thin front-ends over).

## The gap this closes

The devtools path is corpus-BLIND today. `sightmap console list|get` and
`network list|get` are thin HTTP clients over the `browser start` daemon; the
daemon buffers raw `[]sightmap.Message` / `[]sightmap.Request` and renders them
with NO corpus loaded anywhere in that path. Meanwhile the component commands
(query/bounds/inspect/coverage/gap/suggest) each open their OWN CDP and
`sightmap.Load()` client-side — the 85a4 split-brain. So `MessagesForRecord`
(#198) and `RequestsForURL` both have zero non-test consumers; this wires them in.

## Scope (identity annotation only — property extraction is b7e2.2)

1. **Daemon loads the corpus.** The daemon has `*sightmapDir` at `start` (writes
   it into the session file). Hold it in an `atomic.Pointer[sightmap.Corpus]`
   parallel to `collectorPtr`.
2. **Per-request reload (freshness).** Decided with Joel: reload the corpus per
   request (cheap; corpora are tiny) so daemon matches reflect on-disk edits the
   same way the component CLI's fresh `sightmap.Load()` per invocation does.
   Avoids a long-lived daemon serving stale matches mid-authoring. (An mtime
   short-circuit is a fine optimization if per-request I/O ever shows up.)
3. **Annotate in the HANDLER, not the collector.** Keep the collector a pure
   observation buffer (Joel: "collector should stay simple"). In
   registerDevtoolsHandlers: console entries -> `Corpus.MessagesForRecord`;
   network entries -> `Corpus.RequestsForURL` (route+method IDENTITY only — no
   bodies needed, all inputs are on the buffered record).
4. **Wire format.** Wrap each entry as `{record, matches:[...names]}` in
   consoleResult/networkResult (small DTO change touching daemon + CLI).
5. **CLI render.** Show matched def names on `console list` / `network list`.

## Explicitly NOT here

- Request PROPERTY / signal extraction (needs req/rsp headers+bodies, which the
  buffered record lacks; bodies are lazily fetched). That's b7e2.2, layered onto
  this same handler annotation once the resolver + body plumbing exist.
- Eliminating the double corpus load (component CLI still loads client-side).
  Latter step -> b7e2.4 / 85a4.

## Notes

- Ships console + network TOGETHER for consistency (annotating one but not the
  other is worse than neither).
- Not throwaway vs 85a4: 85a4 says grow the protocol FROM the /devtools/* query
  surface, so a corpus-aware daemon returning matched records is exactly its
  curated-op shape.
- Parent: [sightmap-b7e2](/sightmap/yaks/b7/sightmap-b7e2.md). Depends on b7e2.1 (#198) landing (needs MessageMatch /
  MessagesForRecord). Will be a PR stacked atop #198.

---
▸ 2026-08-12 E2E VERIFIED (live headless Chrome, local fixture). console list:

`[0] error cart version mismatch → CartVersionMismatch` (matched), plain log +
extension log left un-annotated. network list: POST /api/checkout/pay →
CheckoutPayment and GET / → PageDocument, both annotated. network get shows
`Matches: CheckoutPayment`. Annotation + per-request corpus load confirmed working.

Two PRE-EXISTING quirks noticed (NOT this PR, flagged to Joel):
1. Initial `--url` navigation's network events aren't captured — collector attaches
   after the first load races through (console IS captured on initial load; network
   isn't). Had to re-fire via `browser eval` to see network entries. Possible
   collector attach-timing follow-up.
2. `console get INDEX` uses plain fs.Parse (not parseFlagsInterspersed like
   `network get`), so `console get 0 --sightmap-dir X` errors; flags must precede
   the index. Trivial CLI-consistency fix if we want it.

---
▸ 2026-08-13 SHORN — landed and released.
