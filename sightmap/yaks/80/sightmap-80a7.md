---
id: sightmap-80a7
title: '''Docs: state selector-hook (data-component/testid) discipline as a prerequisite'
status: hairy
type: docs
priority: 2
created: '2026-07-27T03:30:38Z'
tags:
- docs
---

Plane 0.15.5 eval Phase 3/Phase 4 verdict. On hook-poor apps (no data-testid/data-component), suggest returns nothing, gap says (no stable ancestor) for every cluster, and the authoring loop degenerates to manual inspect/eval; the hardest-won selectors are the most fragile. The docs should state selector-hook discipline (data-component/data-testid) as a PREREQUISITE in the first paragraph, not the appendix. Feeds the broader 'lead with concrete value' docs/positioning goal. Ties to dc26 (suggest/gap candidates). Local-only.
