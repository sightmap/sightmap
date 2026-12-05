---
id: sightmap-530e
title: browser usability gaps from the scripted Voyager run
status: hairy
type: task
priority: 2
created: '2026-11-15T01:00:44Z'
---

#### 2026-11-15T01:00:45Z

*voyager-design*

From the scripted Voyager review run (potemkin scripts/voyager-review-run.mjs, potemkin-f654), using sightmap #552+#556.
1. 'browser tabs new' has no --addr, works only against the one registered session.
2. A just-opened/loading tab gives snapshot no tree and click can't resolve a component: snapshot/click should wait for load (or say 'loading').
3. Component queries can't match a bare role/name (Kite's 'textbox "Message"' only by snapshot id); allow role[name] or :role() in compquery.
4. 'A#0 B' is a parse error: #N only on the last segment.
5. Stale ids from frames that went away remain in the page tree after widgets are superseded.
6. Console/network buffers overflow at ~1000 entries on a 4-min run: make the cap configurable or stream to a file. 
7. 'covered by another element' when a full-pane overlay (expanded widget) is up is correct, but the error could name the covering element so a script can dismiss it.