---
id: sightmap-09f0
title: Browser collector drops boot traffic on chunk-heavy SPAs
status: hairy
type: bug
priority: 3
created: '2026-11-10T01:13:07Z'
tags:
- browser
---

Found probing a customer's Vite SPA (Obvious.ai) with `sightmap browser` during the [Statsig research](https://github.com/cowpaths/joel/blob/yaks/doks/topics/statsig.md#case-obviousai); see the [session note](https://github.com/cowpaths/joel/blob/yaks/sessions/2026/11/delta-statsig-2026-11-09-2007-statsig-integration-research-and-obvious.md).

- **The network buffer filled with chunk downloads.** The app loads about 230 JS chunks on boot, so by the time anything asked, `network list` printed "2240 earlier network entries dropped — buffer overflowed" and the app's own boot requests (Statsig init, Fullstory recorder start) were gone. The skill says the collector keeps about 1000 records. Useful asks: a capture-time filter (by type or URL substring) so scripts and fonts do not crowd out XHR and fetch, or a larger or per-type ring.
- **`navigate` right after `start --detach`** failed once with "no content tab open at localhost:7892", although `status` a moment later showed a tab. A retry with `--tab <id>` worked. It may be a startup race, or the restored profile's tab may not count as a content tab until it is listed.

Workaround used: `browser inject --persist` hooks that record what matters in the page, read back with `eval`.
