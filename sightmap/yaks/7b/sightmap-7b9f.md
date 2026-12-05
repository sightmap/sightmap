---
id: sightmap-7b9f
title: Landing page teaches nonexistent 'iterate' command + aspirational snapshot
status: hairy
type: bug
priority: 2
created: '2026-07-27T03:30:38Z'
tags:
- web
source: https://github.com/sightmap/sightmap/issues/128
---

Plane 0.15.5 eval C4/C5/D3. sightmap.org landing (web/) teaches 'sightmap iterate URL' which does not exist (real: snapshot --coverage), and a hero snapshot format (uid=1_3, [src: ...], 'visible interactive' flags, [Guide] block) the CLI does not produce (real: '42 [Name prop="v"]' lines, memory: header). Fix web/ copy to match shipped commands/output. Distinct from e390 (stale version in docs/). Local-only (our own marketing).
