---
id: sightmap-6a6a
title: Add .sightmap/.session gitignore guidance (runtime state in a committed dir)
status: hairy
type: chore
priority: 3
created: '2026-07-26T02:16:56Z'
tags:
- tooling
- docs
---

The CLI writes .sightmap/.session (runtime session state: ports/pids/profile) into the .sightmap/ directory the docs tell you to commit, with no gitignore guidance. Now that the crosstalk fix (PR #31) always writes <sightmap-dir>/.session, this is more prominent. Fix: have 'browser start' drop a .sightmap/.gitignore (containing .session and snapshots/? no — snapshots are committed) or at least ignore .session; and/or document adding '.sightmap/.session' to .gitignore in the quickstart/integrate docs. Found by Chip's eval (Phase 5).

#### 2026-07-26T15:38:01Z

Validated: Chip's Plane corpus independently ships a .sightmap/.gitignore containing '.session' — exactly the fix proposed here. Good signal to make 'browser start' drop this automatically.