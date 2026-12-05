---
id: sightmap-dc26
title: suggest/gap dead-end on hook-poor apps — surface ids/hrefs/stable data-* as
status: hairy
type: feature
priority: 3
created: '2026-07-26T15:37:26Z'
tags:
- authoring
- suggest
- gap
source: https://github.com/sightmap/sightmap/issues/49
---

On data-testid-free apps, both evals found the promised authoring guidance evaporates: 'suggest' returns 'No candidate selectors found' on a page with 100+ orphans, and every 'gap' cluster reads '(no stable ancestor)' with no -> hints, degrading authoring to raw-DOM spelunking via inspect/eval. But these apps DO have stable hooks the tools ignore: element ids (#main-sidebar, #title-input), href suffixes (Plane's row links), and analytics attrs (data-ph-element). Enhancement: have suggest/gap surface non-testid candidates — stable ids, href$= suffix matches (portable across workspace-slug prefixes), and stable data-* attributes — instead of only data-testid/data-component. Note the portability lesson: href-based selectors embed the workspace slug, so suggestions should prefer href$= suffix form. Origin: Plane eval D8 / Top Five Phase 3.

#### 2026-07-27T03:31:14Z

Plane 0.15.5 eval C11/Phase3: on Plane (no test-id discipline) suggest returned nothing and gap said '(no stable ancestor)' for ALL 145 home orphans, never emitting a single → suggestion. Confirms the hook-poor dead-end; issue rows keyed by dynamic id='issue_<uuid>' which [id^=] can't address offline (see 0fb8.2).