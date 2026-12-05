---
id: sightmap-fbba
title: Canonical Corpus (data) / Matcher (engine) + Def naming + flat corpus wire
status: shorn
type: task
priority: 2
created: '2026-08-03T20:38:59Z'
source: https://github.com/sightmap/sightmap/issues/160
---

Formalize the runtime data model so the library is a clean dependency for downstream consumers (FullStory/lidar, internal SUBTEXT-480) that match observed trees to spec and ship a whole corpus over a wire without a lossy re-compile. Tracks GH #160. Split: Corpus = JSON-tagged data (wire=storage=serve); Matcher = engine built from *Corpus (NewMatcher), never serialized -> deletes serve compiledSightmapJSON. Naming: Def suffix on the rule side (ComponentDef matches Component; RequestDef classifies Request; Corpus=data, Matcher=engine, Match=result). Flat wire IR: source (raw*, hierarchical, ) compiles to a flat ComponentDef{selectors[] compound = only matcher input; parentChain[] ancestor NAMES = classification/display only, omitempty}; refs expanded; stable pre-order. Lean wire View (authoring-only Access/Snapshots/SourceFile/Stability/URL split into a sidecar). New RequestsForURL surface. Children below. RELATED matching-correctness that downstream inherits (fix alongside): [sightmap-753d](/sightmap/yaks/75/sightmap-753d.md) (ViewForURL most-specific-wins), [sightmap-5879](/sightmap/yaks/58/sightmap-5879.md) (trailing-slash routes), [sightmap-9dfa](/sightmap/yaks/9d/sightmap-9dfa.md) (bracket-aware splitSelectors), [sightmap-87ff](/sightmap/yaks/87/sightmap-87ff.md) (model requests). NOTE: Joel owns the sightmap code; these yaks are local planning memory mirroring GH #160.

---
▸ 2026-08-12 STATUS. Core landed (.1-.4/.6 shorn). .5 SLAUGHTERED (obviated — c3a8's

json:"-" ViewDef already makes the wire View lean). Remaining: .7 (delete serve's
bespoke compiledSightmapJSON; serve the Corpus wire directly). .7 is now the FOCUS:
it makes the browser extension an internal consumer of the same Corpus wire subtext/
lidar will consume — dogfooding the format before external lock-in, and retiring the
lossy re-compile. Caveat: changes the wire content/resolver.js expects → extension
client + server must move in lockstep (internal-only, schedulable). Sequenced after
#198/#199 land, before b7e2.2.

---
▸ 2026-08-13 SHORN. All fbba deliverables landed + released (v0.20.0–v0.22.0):

Corpus/Matcher split, Def naming, flat wire IR (selectors[]/parentChain[]),
lean wire ViewDef (json:"-" sidecar), RequestsForURL, and .7 (serve the Corpus
wire, delete compiledSightmapJSON). Every #160 "inherited-correctness" bullet is
in: RequestsForURL (#47), messages defs+matching (#170A), ViewForURL
most-specific-wins (753d), trailing-slash routes (5879), bracket-aware
splitSelectors (9dfa). The ApplyTransform "dead mirror" flagged in #160 gains a
real caller with #205's request resolver, so no forced fold.

#160 also grew a forward-looking "Def/Record/Match/properties symmetry"
principle — that is NOT fbba work; it's delegated to the record-faithfulness
pair #205 (Request headers/bodies + RequestsForRecord) and #206 (Message stack),
tracked under the b7e2 herd. So fbba/#160 is DONE as the architecture cleanup;
proposing to close #160 with those two as the named successors.
