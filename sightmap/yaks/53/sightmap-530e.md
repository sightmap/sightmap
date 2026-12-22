---
id: sightmap-530e
title: browser usability gaps from a scripted agent run
status: shorn
type: task
priority: 2
created: '2026-11-15T01:00:44Z'
---

#### 2026-11-15T01:00:45Z

*agent*

From a scripted agent review run, using sightmap #552+#556.
1. 'browser tabs new' has no --addr, works only against the one registered session.
2. A just-opened/loading tab gives snapshot no tree and click can't resolve a component: snapshot/click should wait for load (or say 'loading').
3. Component queries can't match a bare role/name (a test app's 'textbox "Message"' only by snapshot id); allow role[name] or :role() in compquery.
4. 'A#0 B' is a parse error: #N only on the last segment.
5. Stale ids from frames that went away remain in the page tree after widgets are superseded.
6. Console/network buffers overflow at ~1000 entries on a 4-min run: make the cap configurable or stream to a file. 
7. 'covered by another element' when a full-pane overlay (expanded widget) is up is correct, but the error could name the covering element so a script can dismiss it.

#### 2026-12-22T21:53:13Z

*yak-tidy-2212*

Triage of the inline list against v0.43.0:

1. `tabs new` has no `--addr`: still open
2. a loading tab: unclear
3. role/name in component queries: still open
4. `#N` then a descendant: duplicate of [sightmap-10de](/sightmap/yaks/10/sightmap-10de.md)
5. stale frame ids: unclear
6. small, unreset buffers: folded into [sightmap-f903](/sightmap/yaks/f9/sightmap-f903.md)
7. "covered" errors don't name the covering element (`actions.go`): still open

Next: file 1, 3 and 7 as their own yaks and shear this umbrella.

#### 2026-12-22T22:18:29Z

*yak-tidy-2212*

Split: items 1, 3 and 7 are now their own yaks under [sightmap-cd4b](/sightmap/yaks/cd/sightmap-cd4b.md); 4 and 6 were already folded into 10de and f903. Items 2 (a loading tab) and 5 (stale frame ids) were never reproduced and are dropped; refile with a repro if they recur.

#### 2026-12-22T22:18:30Z

*yak-tidy-2212 · kind: move · from: hairy · to: shaving · thread: ksQQra4Mqt-1RaqlOPxk4d5HZJLOAMg8P5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-12-22T22:18:30Z

*yak-tidy-2212 · kind: move · from: shaving · to: shorn · thread: ksQQra4Mqt-1RaqlOPxk4d5HZJLOAMg8P5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: shaving -> shorn

#### 2026-12-22T22:18:30Z

*yak-tidy-2212 · kind: change · section: none*

No user-facing change.