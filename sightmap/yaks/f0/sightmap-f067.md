---
id: sightmap-f067
title: snapshot --coverage reports 0 orphaned while a view contributes 0 components; the warning is easy to miss
status: hairy
type: feature
priority: 3
created: '2026-11-18T01:28:03Z'
tags:
- coverage
- agent-pilot
---

Test-pilot light run s-1 (2026-11-17): `sightmap snapshot --coverage` on /team/WEB/active printed '626 interactive · 625 direct T1 (100%) · 0 orphaned T3 ✓' and then '⚠ view [TeamIssuesView] contributed 0 components — this page is covered only by global (chrome) components.' The agent's coverage greps (`grep -E 'Coverage|orphan'`) saw only the green line; it found the gap later and patched it with a `TeamIssuesViewRoot` component whose selector is `[data-view=...]`, which satisfies the check without modelling the view. The headline should not be a ✓ when a matched view contributes nothing, and a route-root component that only restates the view selector should be flagged.

#### 2026-11-21T16:52:40Z

*Joel Webber*

We should also use this opportunity to learn more about what's working well/poorly in this coverage model. Please do *not* treat the model as sacrosanct -- it's far from perfect, has never worked as well as we'd like, and we may need to consider alternate models entirely.

It was also conceived before property extraction, so it does a particularly poor job of covering those cases. And we haven't really thought carefully through what it even *means* to cover properties, given that the space is so noisy and open-ended.

#### 2026-12-22T21:52:37Z

*yak-tidy-2212*

Moved out of [sightmap-cd4b](/sightmap/yaks/cd/sightmap-cd4b.md) (browser gaps): this is a spec/authoring/coverage concern.
