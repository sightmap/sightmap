---
id: sightmap-b7e2.7
title: Chain-matching entry point on match.Matcher (nearest-enclosing name + tag-union
status: shorn
type: feature
priority: 2
created: '2026-08-13T21:38:25Z'
parent: sightmap-b7e2
tags:
- runtime-evaluation
---

The library matcher only matches a full ComponentNode tree (Matcher.Match). A consumer that evaluates a stream of individual observed elements — each carrying only its own root->leaf ancestor chain, not a tree — has no first-class entry point, so it reimplements the spec's component identity/tag resolution by hand (and URL-blind).

Add a chain API that takes one element's ancestor chain (root->leaf observed element identities) + pageURL and returns the matches along it, applying the spec's two resolution rules directly:
  - name: nearest-enclosing wins (deepest matching level)
  - tags: union across every matching level

Route-aware, so view-scoped components apply on the chain (the hand-rolled consumer matchers are global-only today).

Assemblable from exported pieces already (ParseQueries(Components(url)) -> build a single-branch ComponentNode spine from the chain -> FindAllMatches, which already yields every (node,query) match), so this is additive packaging, not new matching semantics. Belongs as a first-class API so the spec's resolution lives once in the shared lib and consumer signal-path naming becomes route-aware in the process.

Proposed shape (final type owner's call):
  func (m *Matcher) MatchChain(chain []sightmap.Element, pageURL string) []ChainMatch   // depth-annotated
or the two spec-policy conveniences:
  func (m *Matcher) NamesForChain(chain []sightmap.Element, pageURL string) []string    // nearest
  func (m *Matcher) TagsForChain(chain  []sightmap.Element, pageURL string) []string    // union

Consumer feeds it via a small (observed-selector-part -> sightmap.Element) projection. Unblocks retiring a downstream consumer's parallel single-chain matcher (FullStory/lidar signal/sightmap).

## Update 2026-08-13

PR up: https://github.com/sightmap/sightmap/pull/214 (`feat/match-chain`, standalone off `main`, not in the #209 stack). Implements `match.Matcher.MatchChain` + `NamesForChain` (nearest-enclosing) + `TagsForChain` (union, deduped/sorted), route-aware via pageURL. Purely additive over `ParseQueries`/`Components`/`FindAllMatches`; `minor` changeset. Green + gofmt clean. No upstream issue filed (per Joel).

---
▸ 2026-08-13 SHORN — PR #214 merged (v0.24.0). MatchChain/NamesForChain/TagsForChain landed on match.Matcher, route-aware.
