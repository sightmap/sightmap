---
id: sightmap-d28a
title: '''Corpus shadowing: nested .sightmap silently wins over root corpus from a subdir,'
status: hairy
type: bug
priority: 2
created: '2026-07-27T03:30:38Z'
tags:
- corpus
source: https://github.com/sightmap/sightmap/issues/127
---

Plane 0.15.5 eval Phase 5. With a nested apps/web/.sightmap AND a root corpus, running from the subdir makes the nested corpus silently win: [View: <wrong>] and its memory served as truth, no 'a parent corpus also exists' hint. Fix: when resolving the corpus dir, note/announce if other .sightmap dirs are in scope (ancestor or descendant), or at least log which corpus won. Local-only (discovery ergonomics).
