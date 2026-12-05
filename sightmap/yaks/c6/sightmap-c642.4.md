---
id: sightmap-c642.4
title: 'DESIGN: ratify package taxonomy + command surface (RATIFIED)'
status: shorn
type: idea
priority: 1
created: '2026-07-24T21:12:33Z'
parent: sightmap-c642
---

RATIFIED. Three-tier architecture (refines the original two-level idea):
  A. Subsystems — cohesive packages, the library surface external callers (Subtext) build against.
  B. Operations — a SMALL curated set of composed entrypoints living INSIDE subsystems (observe.Page, coverage.Score, viewset.Append). A few map 1:1 to a command; that's the exception, not a rule.
  C. CLI adapters — cmd_*.go, thin, never imported.
There is NO 'commands-as-library' layer. Package boundaries follow dependency cohesion, not the CLI/docs-nav menu. CLI stays FLAT.

Ratified decisions:
- Rename sightmap.Session -> sightmap.Corpus (retire 'Session' entirely; callers hold *browser.CDPConn + *sightmap.Corpus).
- observe is the live-acquisition package (imports browser + corpus + match + coverage + render); sightmap/corpus stays offline/browser-free.
- Tool taxonomy = browser-use surface (navigate, snapshot, screenshot, click/fill/hover/scroll/keypress/drag/wait-for/dialog, eval, console, network) vs authoring surface (capture, inspect, suggest, discover, gap, sel-probe/sel-check, coverage/multi-coverage/report, validate/lint/search). snapshot is browser-use; capture is authoring. Maps 1:1 onto the two skills.
- 'tab' is our word for a page/target (subtext-live 'view' collides with sightmap views and will be revisited on that side; chrome-devtools uses 'page'). Keep --tab/tabs.
- Tolerate the capture-name overlap with subtext capture_status (different namespaces); add a one-line docs note.

Deliverable: committed go/ARCHITECTURE.md — package list, command->subsystem map, Tier-B entrypoints, browser-use vs authoring taxonomy, and the subtext-live / chrome-devtools harmonization notes. Blocks .5-.12.
