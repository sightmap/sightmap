---
id: sightmap-5e77.2
title: browser skill — reframe console/network as corpus-matched entities; add messages
status: shorn
type: feature
priority: 2
created: '2026-08-15T17:30:00Z'
parent: sightmap-5e77
tags:
- browser
- skill
---

`skills/sightmap-browser` currently frames `console`/`network` as ad-hoc "debug
what the page logged/requested" streams. Update it to teach them as the RUNTIME
view of corpus entities:
- each `network list`/`console list` line leads with a `[MatchedDefName]` (or
  `[--]` when unmatched) slot, then the record payload, then extracted
  `{name=value}` pairs — mirror the snapshot's `[Component attr=val]` framing.
- `messages:` (SEP-0006): what a matched console/exception record looks like, and
  that an exception folds in as `level=exception` with a stack (`top.function`,
  etc.) addressable via message `properties:`.
- how to read a request match + its extracted properties in `network get`.
- note the attach/observe-only reality: bootstrap traffic may pre-date capture;
  refresh or re-trigger to observe.

Ground in verified output from the live SFDC run.

#### 2026-08-18T15:12:44Z

Shorn: landed in PR #223 (merged, commit 31ae338 on main). Issue #222 closed.