---
id: sightmap-53f1
title: 'Snapshot hygiene: exclude non-content nodes from snapshot/tree output — (1) the tool''s own injected #__sightmap-overlay/#__sightmap-tooltip (currently isVisible+!isIgnored, so they enumerate as bogus candidates in --tree-out/--json), (2) non-rendered head material (<head>,<script>,<meta>,<link>,<style>,<title>). Affects snapshot, --tree-out, --json; matters for downstream authoring/coverage/goldens that walk the raw ComponentNode tree. Discovered capturing Burrito golden fixtures for the jev experiment.'
status: hairy
type: task
priority: 2
created: '2026-09-20T14:46:45Z'
tags:
- snapshot
- capture
- cleanup
---
