---
id: sightmap-df61
title: browser eval does not await a returned promise (returns {})
status: shorn
type: bug
priority: 2
created: '2026-07-31T21:46:33Z'
tags:
- browser
- eval
- devtools
source: https://github.com/sightmap/sightmap/issues/131
---

#### 2026-12-22T21:50:28Z

*yak-tidy-2212*

Already fixed upstream: be65c683 (#302): eval awaits a returned promise (`awaitPromise`); GitHub #131 is closed. Found in a triage of open browser yaks against v0.43.0 (code inspection).

#### 2026-12-22T21:50:29Z

*yak-tidy-2212 · kind: move · from: hairy · to: shaving · thread: ksQQra4Mqt-1RaqlOPxk4d5HZJLOAMg8P5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-12-22T21:50:30Z

*yak-tidy-2212 · kind: move · from: shaving · to: shorn · thread: ksQQra4Mqt-1RaqlOPxk4d5HZJLOAMg8P5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: shaving -> shorn

#### 2026-12-22T21:50:30Z

*yak-tidy-2212 · kind: change · section: none*

No user-facing change.
