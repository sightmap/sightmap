---
id: sightmap-b7e2.1
title: Match console/exception messages against the corpus at runtime (console sibling
status: shorn
type: feature
priority: 2
created: '2026-08-05T12:00:00Z'
parent: sightmap-b7e2
tags:
- runtime-evaluation
---

The SEP-0006 PR (#113) lands the `messages:` entity as **declaration + validation only**
in `go/sightmap` (MessageDef, checkMessages, unknown-field/type checks). Nothing
derives console/exception records from a live session or matches them against
`messages:` definitions. This is the runtime half, and it is the direct
console/exception analogue of the requests story in [sightmap-87ff](/sightmap/yaks/87/sightmap-87ff.md) / GH #47
(which is explicitly two layers: layer 1 = model requests in the corpus, landed
in #112; layer 2 = enrich the network devtools by matching captured traffic —
still open).

Scope for the message runtime half:

1. **A runtime record type.** A console/exception record: `level` + text (+ source /
   timestamp). Note this does NOT belong in `go/match` — that package is DOM
   selector / NFA machinery over a component tree. A console record is a flat
   stream and matching is trivial (case-insensitive level equality + one RE2
   `regexp` per def). The request precedent put its predicate in `go/sightmap`
   (`RequestsForURL`), so a `MessagesForRecord`-style predicate belongs alongside
   `MessageDef` there, not in `match`.
2. **CDP derivation.** Derive records from `Runtime.consoleAPICalled`,
   `Runtime.exceptionThrown`, and `Log.entryAdded` in the devtools/collector
   layer (`sightmap devtools`), normalizing to the six-level vocabulary
   (log/debug/info/warn/error/exception; CDP `warning` → `warn`). This is the
   empirical behavior the SEP's `level: EXCEPTION` correction rests on — confirm
   it against the real collector while implementing.
3. **Matching + the deferred runtime MUST.** Apply defs to records and surface
   the runtime multi-match ambiguity (SEP-0006 Conformance: "MUST warn when a
   live record matches more than one entry"), which the lib currently documents
   as a consumer obligation, not code.

Related deferred runtime halves worth tracking together (all "declaration+validation
landed, evaluation deferred"): request-property extraction from live traffic
(SEP-0005; see [sightmap-8b0a](/sightmap/yaks/8b/sightmap-8b0a.md)), and signals evaluation (SEP-0007). Consider an
umbrella so the runtime side of the 0005/0006/0007 triad is coherent rather than
three orphan issues that each rediscover the CDP-derivation + record-type work.

Not started; blocked on nothing (the lib types exist). Filed as GH #170 (sibling
of #47).

---
▸ 2026-08-10T20:56:22Z

Reparented under umbrella [sightmap-b7e2](/sightmap/yaks/b7/sightmap-b7e2.md) (runtime matching triad, minus SEP-0007
signals eval which is parked pending team discussion). ID 6d21 → b7e2.1; no
external references to update (was only self-referenced).

**Scope narrowed after reading the code:** scope items 1 (record type) and 2 (CDP
derivation) *already exist* in `go/browser/collector.go`. `ConsoleEntry{Level,
Text, Ts, Index, Tab}` already captures console + exceptions, folds uncaught
exceptions in as `level: "exception"` (the exact SEP-0006 correction), and
normalizes CDP `warning` → `warn` via `consoleLevel`. There's already a
`ConsoleFilter` with exact-level match. So the real remaining work is item 3
only: a corpus-aware match predicate (a `MessagesForRecord`-style function in
`go/sightmap` taking a `ConsoleEntry`-shaped record + the `messages:` defs) plus
the deferred multi-match MUST. The `console` devtools command (`runConsole`,
`cmd_devtools.go`) is corpus-unaware today and is the natural CLI surfacing
point, but per the umbrella's lib-boundary framing that surfacing is optional —
the predicate is the deliverable subtext consumes. Consider lifting/sharing the
`ConsoleEntry` record shape so the lib predicate doesn't depend on the browser
package.

---
▸ 2026-08-11 REASSESSED atop the c3a8 restructuring stack (#193-196). SMALL/clean now:

sightmap.Message (observed record, level/text/ts) + MessageDef both exist and are
complete; collector already derives the six-level vocab incl `exception`. Remaining
is only the lib predicate: add a MessageMatch result type + Corpus.MessagesForRecord
(case-insensitive level equality + one RE2 regexp per def) + the deferred multi-match
MUST (warn on >1 match). Family-B flat matching = a Corpus method in sightmap, NOT
the match NFA. No input-model work needed. Quick win.

---
▸ 2026-08-13 SHORN — landed and released.
