---
id: sightmap-d94b
title: '''First-class CI checks: drift gate + accessible-name-quality (raw i18n key)'
status: hairy
type: feature
priority: 3
created: '2026-07-26T15:37:26Z'
tags:
- lint
- coverage
- ci
source: https://github.com/sightmap/sightmap/issues/50
---

Chip's Plane .sightmap/tests/ hand-rolled two checks that want to be first-class CLI features: (1) a DRIFT GATE — fail (nonzero) when any mapped component reports '0 matches' on its view, excluding declared state-dependent components (portals). Today this is grep against snapshot [Warnings]; make it a real command/flag (e.g. 'sightmap coverage --fail-on-drift' or 'sightmap drift', with a per-component 'state_dependent'/'stability: stub' exclusion). (2) An ACCESSIBLE-NAME-QUALITY lint — flag accessible names that look like raw i18n keys (/^[a-z0-9_]+\.[a-z0-9_]+\.[a-z0-9_]+$/), which catches an entire bug class (missing translation keys leaking into aria-labels) app-wide and is nearly free from a snapshot. The bare a11y tree already surfaced exactly this real Plane bug. These also seed the test-substrate direction ([sightmap-ecc9](/sightmap/yaks/ec/sightmap-ecc9.md)). Origin: Plane eval Part 2 §2/§3.
