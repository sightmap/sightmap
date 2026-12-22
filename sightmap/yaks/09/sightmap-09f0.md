---
id: sightmap-09f0
title: Browser collector drops boot traffic on chunk-heavy SPAs
status: shorn
type: bug
priority: 3
created: '2026-11-10T01:13:07Z'
tags:
- browser
---

Found probing a Vite SPA (Obvious.ai) with `sightmap browser` during a Statsig integration investigation.

- **The network buffer filled with chunk downloads.** The app loads about 230 JS chunks on boot, so by the time anything asked, `network list` printed "2240 earlier network entries dropped — buffer overflowed" and the app's own boot requests (Statsig init, Fullstory recorder start) were gone. The skill says the collector keeps about 1000 records. Useful asks: a capture-time filter (by type or URL substring) so scripts and fonts do not crowd out XHR and fetch, or a larger or per-type ring.
- **`navigate` right after `start --detach`** failed once with "no content tab open at localhost:7892", although `status` a moment later showed a tab. A retry with `--tab <id>` worked. It may be a startup race, or the restored profile's tab may not count as a content tab until it is listed.

Workaround used: `browser inject --persist` hooks that record what matters in the page, read back with `eval`.

#### 2026-12-22T21:50:41Z

*yak-tidy-2212*

Already fixed upstream: the static-request ring (#558) keeps chunk downloads out of the XHR/fetch ring; the second bullet (readiness right after start) lives on [sightmap-a13e](/sightmap/yaks/a1/sightmap-a13e.md). Found in a triage of open browser yaks against v0.43.0 (code inspection).

#### 2026-12-22T21:50:42Z

*yak-tidy-2212 · kind: move · from: hairy · to: shaving · thread: ksQQra4Mqt-1RaqlOPxk4d5HZJLOAMg8P5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-12-22T21:50:43Z

*yak-tidy-2212 · kind: move · from: shaving · to: shorn · thread: ksQQra4Mqt-1RaqlOPxk4d5HZJLOAMg8P5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: shaving -> shorn

#### 2026-12-22T21:50:43Z

*yak-tidy-2212 · kind: change · section: none*

No user-facing change.
