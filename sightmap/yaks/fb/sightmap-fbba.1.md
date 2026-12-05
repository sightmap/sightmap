---
id: sightmap-fbba.1
title: Corpus = JSON-tagged wire data (lean View)
status: shorn
type: task
priority: 2
created: '2026-08-03T20:39:20Z'
parent: sightmap-fbba
---

Add JSON tags to Corpus/View so it is the single wire/storage/serve representation. Introduce Matcher as the engine built from *Corpus (holds the compiled NFA cache, never serialized). Delete cmd/sightmap serve compiledSightmapJSON (lossy + CLI-local).

#### 2026-08-03T22:11:22Z

SLICE 1 done (code, green): Corpus/View/RequestDef are now JSON-serializable as the lean wire form. corpus.go: Corpus tagged memory/globals/views/requests; View wire fields tagged name/route/memory/components/requests, authoring fields (Stability/Access/URL/Snapshots/SourceFile) marked json:-" so they stay OFF the wire. request.go: RequestDef/Payload/Field json tags. NEW corpus_wire_test.go: round-trip + asserts authoring tokens absent. gofmt/build/vet/full go test ./... PASS. NOTE: the json:-" approach delivers fbba.5's wire outcome (authoring fields off the serialized View) with ZERO caller churn -- no physical relocation needed. REMAINING for fbba.1 (next slice, bigger/decision-laden): extract a Matcher engine (pull mu/cache + MatchTree/Components/entryFor/GlobalComponentNames out of Corpus so Corpus is pure data) and delete cmd_serve compiledSightmapJSON (serve the Corpus wire directly). Uncommitted; Joel owns PR/changeset.

#### 2026-08-03T22:35:44Z

Matcher-engine extraction + compiledSightmapJSON deletion split out to a new sibling yak to layer in later (per Joel). The JSON-wire-tags deliverable is complete -> shorn.