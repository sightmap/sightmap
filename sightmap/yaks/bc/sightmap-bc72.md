---
id: sightmap-bc72
title: 'Investigate KevinM''s Mobile DOM experiment: data sources and relevance to sightmap/lidar mobile'
status: shorn
type: research
priority: 3
created: '2026-11-23T22:22:01Z'
---

#### 2026-11-23T22:22:12Z

*delta:mobile-dom-review · kind: move · from: hairy · to: shaving · thread: ksQQGy7JgYC-T6eJH8Emp3eAiJLOAHqA05IBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-11-23T22:24:14Z

*delta:mobile-dom-review*

Decision: read the code at cowpaths/mn kmargatan/mobile-dom @ c1d276b6 (not run). Mobile DOM reads no view trees: it pulls top-200 click selectors per Fullstory Page (compute_metric, DIMENSION_CSS, native-mobile filter) over the public Fullstory MCP, tries them into a tree after framework trim rules; names from Named Elements via discover_org_context; OS split from selector root token; versions/packages from more compute_metric dimensions. Worth keeping for sightmap mobile (corpus seeding, population coverage, drift, trim rules). Findings in /doks/topics/mobile-dom.md; two sources saved (code snapshot, Slack announcement).

#### 2026-11-23T22:24:16Z

*delta:mobile-dom-review · kind: move · from: shaving · to: shorn · thread: ksQQGy7JgYC-T6eJH8Emp3eAiJLOAHqA05IBxBCA0aLJyrhJPreUvVwLftHG*

moved: shaving -> shorn

#### 2026-11-23T23:00:42Z

*delta-agent*

Follow-up on Chandler's Slack note: compared rules.json with lidar's mobile wrapper handling (comps/heuristics_mobile.go wrapperKind + comptree collapse, mn 32d7c0b9) and added surveyor angles (tap-weighted gaps, share-of-taps coverage, app version as deploy calendar). New sections in /doks/topics/mobile-dom.md; Chandler's note saved as a source.
