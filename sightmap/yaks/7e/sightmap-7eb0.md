---
id: sightmap-7eb0
title: Session-file keying breaks the recommended bootstrap order (start without .sightmap,
status: shorn
type: bug
priority: 2
created: '2026-07-27T03:30:38Z'
tags:
- browser
---

Plane 0.15.5 eval C18/P5-7. Recommended bootstrap: start session (writes /tmp/sightmap-session when no .sightmap exists), agent then creates .sightmap/. After that, every command keys the session on <sightmap-dir>/.session, finds nothing, falls back to default port 7892, and status calls the live session an 'orphan'. Errors point at the wrong cause. Fix: reconcile session lookup with the create-corpus-after-start flow (e.g. adopt the /tmp session, or migrate the session file, or warn with the real cause). Related to isolation work (#31) and 6689. Local-only.

#### 2026-12-22T21:50:31Z

*yak-tidy-2212*

Already fixed upstream: c15da219 (#312): `start` creates the corpus dir before touching the session file. Found in a triage of open browser yaks against v0.43.0 (code inspection).

#### 2026-12-22T21:50:31Z

*yak-tidy-2212 · kind: move · from: hairy · to: shaving · thread: ksQQra4Mqt-1RaqlOPxk4d5HZJLOAMg8P5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-12-22T21:50:32Z

*yak-tidy-2212 · kind: move · from: shaving · to: shorn · thread: ksQQra4Mqt-1RaqlOPxk4d5HZJLOAMg8P5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: shaving -> shorn

#### 2026-12-22T21:50:32Z

*yak-tidy-2212 · kind: change · section: none*

No user-facing change.
