---
id: sightmap-9691
title: '''[Snapshot check] ''''wrong page captured?'''' false-positives on unmapped-but-correct'
status: hairy
type: bug
priority: 3
created: '2026-07-26T02:16:44Z'
tags:
- coverage
- ux
source: https://github.com/sightmap/sightmap/issues/51
---

The snapshot-check heuristic flags 'view root components all unmatched — wrong page captured?' whenever a view's declared root components don't match. On a legitimately-unmapped-or-thin view showing a perfectly correct page, this misleads the agent into re-snapshotting / distrusting a good page (both A/B agents in Chip's Phase 4 burned commands on it; I also saw it fire on burrito's cold-loaded Confirmation/ItemDetail). Fix: make the warning less absolute — e.g. only when the URL clearly mismatches the view route, or downgrade to an advisory that names the expected components without asserting 'wrong page'. Found by Chip's eval (Phase 4).
