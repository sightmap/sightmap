---
id: sightmap-fbba.6
title: Extract Matcher engine from Corpus (Corpus = pure data)
status: shorn
type: task
priority: 2
created: '2026-08-03T22:35:44Z'
parent: sightmap-fbba
---

Deferred slice of the canonical Corpus/Matcher split (fbba, GH #160); the JSON-wire-tags half landed in fbba.1. Remaining: (1) pull the lazy compiled-query cache (mu/cache/queryCacheEntry) + the match methods (MatchTree, Components, entryFor, GlobalComponentNames) out of Corpus into a Matcher engine built via NewMatcher(Corpus), leaving Corpus as pure serializable data; update all Corpus.MatchTree/Components callers. (2) delete cmd_serve compiledSightmapJSON and serve the Corpus wire directly. CAUTION: (2) changes the serve wire the browser EXTENSION consumes -- coordinate extension client + server together (compiledComponent uses a joined selector string + name/parentChain/properties; the Corpus wire uses SightmapComponent with a selectors[] array). Do (1) first (safe, internal); gate (2) on an extension update. Interacts with the Def rename (fbba.2) for the Matcher + result type names.

#### 2026-08-03T23:28:57Z

DONE (code, green) as PR #163 (stacked on #162 -> #161). matcher.go: Matcher{corpus,cache} + NewMatcher; MatchTree/Components/entryFor + queryCacheEntry moved off Corpus. Corpus is now pure serializable data (removed mu/cache/sync import). ~9 callers updated (per-scope NewMatcher; observe.Page shares one matcher across MatchTree+Components). corpus_test.go + ARCHITECTURE.md updated. gofmt/build/vet/full go test ./... PASS. compiledSightmapJSON deletion split to fbba.7 (needs browser-extension coordination).