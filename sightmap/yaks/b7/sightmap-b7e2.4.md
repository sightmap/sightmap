---
id: sightmap-b7e2.4
title: Eliminate the double corpus load — converge component commands onto the daemon-resident
status: hairy
type: feature
priority: 4
created: '2026-08-12T01:21:17Z'
parent: sightmap-85a4
depends_on:
- sightmap-b7e2.3
tags:
- runtime-evaluation
---

Latter step. Once b7e2.3 makes the daemon corpus-aware, the corpus is loaded in
TWO places during a session: the daemon (for devtools console/network
annotation) and each component CLI command (query/bounds/inspect/coverage/gap/
suggest, which `sightmap.Load()` client-side and match client-side over their own
CDP connection). Accepted as a transient during b7e2.3; this yak removes it.

Convergence = component commands stop loading the corpus (and eventually stop
opening their own CDP) and instead read matches from the daemon-resident corpus.
That is effectively the on-ramp to **[sightmap-85a4](/sightmap/yaks/85/sightmap-85a4.md)** (daemon owns the CDP; CLI/MCP
are thin front-ends over a curated RPC protocol) — this yak is the corpus half of
that migration and may simply be absorbed into the 85a4 effort when it's taken on.

Deliberately deferred (Joel, 2026-08-11): "we'll want to eliminate the double-load
... make it one of the latter steps." Do NOT start before b7e2.3 lands and the
per-request-reload daemon corpus is proven. Low priority; parked pending the 85a4
go-ahead.

Parent: [sightmap-b7e2](/sightmap/yaks/b7/sightmap-b7e2.md). See also [sightmap-85a4](/sightmap/yaks/85/sightmap-85a4.md) (the full daemon-owns-everything
north star).

#### 2026-08-18T15:13:01Z

Reparented b7e2 → 85a4: double corpus-load convergence belongs to the daemon-RPC effort (85a4), not the now-complete runtime-matching umbrella.