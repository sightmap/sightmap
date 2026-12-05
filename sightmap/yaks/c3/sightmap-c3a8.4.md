---
id: sightmap-c3a8.4
title: Consolidate engines into match; collapse the redundant NFA front doors
status: shorn
type: task
priority: 2
created: '2026-08-11T00:24:25Z'
parent: sightmap-c3a8
depends_on:
- sightmap-c3a8.3
tags:
- architecture
---

One coherent engine package with one front door per Def family.

- Move the `sightmap.Matcher` wrapper (matcher.go) into `match`; it becomes
  `match.NewMatcher(*sightmap.Corpus)` -> `*match.Matcher` (kills the
  `sightmap.Matcher` vs package-`match` naming collision).
- Collapse the three redundant doors into the NFA -- `MatchTree`,
  `ApplySightmap`, `FindConflicts` (the latter two are single-caller thin
  wrappers: cmd_sel_probe's `len(ApplySightmap(...))` and observe's
  `FindConflicts`) -- into `Matcher.Match` / `Matcher.Conflicts`. URL-less =
  corpus-less matcher or `url == ""`.
- Establish the matcher-per-family shape (consistent `Match(observed) ->
  result`, differing internals): component NFA (built on the selector primitive),
  request matcher (route + method + headers + payload/field + extraction --
  non-trivial), message matcher (level + regex), view matcher (URL). Request/
  message/view may start as stubs; the runtime bodies land under [sightmap-b7e2](/sightmap/yaks/b7/sightmap-b7e2.md).
- The atomic selector primitive (`ParseSightmapSelector`, `Matches`) lives in
  the `sightmap` model (folded in via .3, since lint/validate need it and
  `SelectorPart` is model data); the NFA in `match` COMPOSES that primitive over
  the tree. So `sel` does NOT become a `match` package -- `match` just calls the
  model's primitive. `compquery` stays in `cmd/sightmap` (resolved knot) --
  revisit only if component-refs inside defs become real.
- Fix `sightmap/doc.go` (still says "thread-safe Session"; the type is Matcher).

#### 2026-08-11T13:19:03Z

DONE (branch refactor/matcher-api, PR #195 stacked on #194, green): collapsed the
three NFA doors into one Matcher. MatchTree->Match; FindConflicts->Matcher.Conflicts
(observe uses m.Conflicts(root,url)); ApplySightmap removed (sel-probe uses a
throwaway Matcher over a one-def Corpus); Match now populates ComponentMatch.Tags
(no readers, so no-op); refreshed stale sightmap/doc.go. Per-family matchers
(request/message/view) deliberately NOT stubbed -- real bodies land with runtime
b7e2/#170. build/vet/test + conformance + examples + gofmt green. Shearing.