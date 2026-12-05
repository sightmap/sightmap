---
id: sightmap-9dfa
title: splitSelectors is not bracket/quote-aware — commas inside [attr*="a, b"] shred
status: shorn
type: bug
priority: 2
created: '2026-07-26T02:16:09Z'
tags:
- loader
- selectors
source: https://github.com/sightmap/sightmap/issues/35
---

Validated in go/sightmap/loader.go splitSelectors (L300). Selector-list splitting tracks () paren depth only; it does NOT track [] bracket depth or quote state. So a single valid selector like input[placeholder*="Search places, movies, books"] is split at the commas inside the attribute value into invalid fragments, which then fail validate. This is why Top Five's ItemSearchInput shipped as a validate error. Fix: track [] depth and "/' quote state (skip commas inside brackets/quotes) in addition to parens.
