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
