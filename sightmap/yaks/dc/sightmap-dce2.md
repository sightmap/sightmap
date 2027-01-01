---
id: sightmap-dce2
title: 'Daemon navigation log: URL and how the page got there, read with --since'
status: shaving
type: task
priority: 2
created: '2027-01-01T20:34:22Z'
parent: sightmap-afb5
tags:
- browser
- cli
---

Part 3 of [sightmap-afb5](/sightmap/yaks/af/sightmap-afb5.md). The daemon records each navigation of a tab over CDP (Page.frameNavigated, navigatedWithinDocument, history entry events), as a log beside network and console: URL, and pushed / replaced / traversed / reloaded / loaded, with a `--since` window like the other two. A CLI command reads it (name to settle, beside `network list` and `console`). sightkick then deletes its injected history watcher ([sightkick-fc49](sightkick:sightkick-fc49), -c2b6, -5e7a).

#### 2027-01-01T20:35:04Z

*sightmap-navlog · kind: move · from: hairy · to: shaving*

moved: hairy -> shaving

#### 2027-01-01T20:42:02Z

*sightmap-navlog*

Explored live Chrome 159: getNavigationHistory entry ids classify same-doc events (same id=replaced, new id after current=pushed, existing id=traversed); cross-doc same id=reloaded; new id in same slot=replaced. Chrome batches (double pushState) need per-batch fetch + one-step-at-a-time model. Plan: go/browser/navlog.go + /devtools/navigations + `sightmap navigations list`.

#### 2027-01-01T20:49:16Z

*sightmap-navlog*

Core done and committed: go/browser/navlog.go (step/observe/read, history-id classification, batch stepping, retry on "Not attached to an active page"), unit tests + Chrome test (TestCollector_NavigationLog_Chrome, 24 steps incl. Navigation API, reload, back/forward, redirect-replaceState, cross-origin, unreachable). Next: /devtools/navigations, CLI `sightmap navigations list`, docs/skill/changeset, PR.

#### 2027-01-01T20:56:38Z

*sightmap-navlog*

Rewrote classification as burst search (classify in navlog.go): one history read per burst (15ms quiet debounce), replay of push/replace/traverse sequences fit to the history read incl. URLs; fallback loaded/pushed. Endpoint /devtools/navigations + `sightmap navigations list` committed with tests (Chrome e2e in browser + cmd). Remaining: docs, skill mirror, browserUsage, changeset, live run evidence, PR.

#### 2027-01-01T21:04:54Z

*sightmap-navlog*

PR opened: https://github.com/sightmap/sightmap/pull/643 (branch navigation-log). Command: `sightmap navigations list [--tab ID] [--after SEQ] [--since navigate] [--limit N] [--json]`; endpoint /devtools/navigations. go vet + go test ./... pass; Chrome-backed tests pass (-race). Not shorn; left for the parent.

#### 2027-01-01T21:12:51Z

*sightmap-navlog-2*

Added `sameDocument` to every navigation entry (PR #643, pushed on navigation-log): the entry's flag is the CDP event that produced it (navigatedWithinDocument = true, frameNavigated = false), so it survives burst handling and the fallback kinds. Docs, skill + mirror and changeset say what it means. Tests: per-kind and per-burst unit tests, JSON shape, --after/dropped window test, Chrome tests for back across documents, back between pushState entries, and a same-URL link click. Plain output unchanged.

#### 2027-01-01T21:14:07Z

*poppy-design*

PR [#643](https://github.com/sightmap/sightmap/pull/643): `sightmap navigations list [--tab] [--after SEQ] [--since navigate] [--limit N] [--json]`, a per-tab log of loaded, reloaded, pushed, replaced and traversed with `sameDocument` on every entry (from the CDP event: `navigatedWithinDocument` or `frameNavigated`), sequence numbers so a reader takes what came after its last entry, and drop counts in the window. Classification reads `Page.getNavigationHistory` after each burst of events. Known limit: a traversal undone inside one burst (Back then Forward in one task) is misclassified. The consumer is [sightkick#88](https://github.com/sightmap/sightkick/pull/88). Shearing when #643 merges.
