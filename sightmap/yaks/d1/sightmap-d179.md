---
id: sightmap-d179
title: browser bounds takes component NAMEs only (not the query grammar), unlike click/fill/hover/wait-for; wait-for help omits --component/--view
status: shorn
type: bug
priority: 2
created: '2026-08-25T23:13:55Z'
tags:
- cli
- docs
- skills
source: https://github.com/sightmap/sightmap/issues/273
---

Surfaced by a second external session, and VERIFIED in code. `browser bounds`
accepts component **names** only, while every other interaction command accepts
the full component-query grammar. This inconsistency is the likely SEED of the
(false) finding-2 claim "queries don't resolve through a parent" — an agent
probing with `bounds` saw parented/predicated queries fail and over-generalized.

## Verified (go/cmd/sightmap)
- `boundsByComponent` (cmd_browser_bounds.go ~L173-193) lowercases the arg and
  compares it to the component NAME: exact case-insensitive, or `strings.Contains`
  with `--substring`. It never calls `compquery`. So:
  - `bounds 'NavLink'` -> all NavLink instances (name match, multi).
  - `bounds 'NavLink[label="Books"]'` -> literal string vs names -> "matched no
    component".
  - `bounds 'ConversationItem MenuButton'` -> literal string -> no match.
- Contrast: `click`/`fill`/`hover`/`scroll` (resolveTarget -> resolveComponentQuery)
  and `wait-for --component` (waitForComponent) all go through
  `compquery.ParseQuery` -> full predicates + descendant chains.
- The usage line calls the arg `QUERY...` (cmd_browser.go L89), which is
  misleading given it's name-only.

## Two fixes
1. **`bounds` — make it accept the query grammar (preferred).** Parse the arg
   with `compquery.ParseQuery` and select with `compquery.FindCandidates`
   (returns ALL matches, so bounds keeps its multi-match / `--all` semantics while
   gaining predicates + descendant chains). This removes the trap and unifies
   bounds with the other commands.
   - Minimal alternative if we don't want the behavior change: rename the arg
     `QUERY...` -> `NAME...` in the usage + flag help and state it's name-only
     (exact/`--substring`), no predicates/descendants.
2. **`wait-for` help.** The usage line (cmd_browser.go L86) lists only
   `--url | --selector | --load`; add `--component QUERY` and `--view NAME`
   (both already implemented — waitForComponent + the view variant — and
   documented in the sightmap-browser skill, just missing from `--help`).

## Bonus (optional, same area)
The "Interaction (IDs from sightmap snapshot output)" heading + `click COMPONENT-ID`
framing under-sells that these commands also accept a component query. A word in
the usage would help, though the sightmap-browser skill already covers it.

Related: this is the root cause behind the finding-2 error corrected in the faa7
herd (already shipped). Upstream issue filed — see source.

#### 2026-08-26T12:31:02Z

Fixed in PR #274 (https://github.com/sightmap/sightmap/pull/274), base main, Closes #273. bounds default path now uses compquery.ParseQuery + FindCandidates (predicates + descendant chains, multi-match preserved); --substring stays name-only fuzzy; --all unchanged. wait-for --help now lists --component/--view. Behavior note: default name match is now case-sensitive/exact (consistent with click/fill/hover); --substring covers fuzzy. build/vet/gofmt/test all green; patch changeset. Awaiting review.