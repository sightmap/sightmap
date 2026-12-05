---
id: sightmap-e1b4
title: Coverage/capture/snapshot green-light blank & unrendered pages
status: shorn
type: bug
priority: 2
created: '2026-07-26T15:36:36Z'
tags:
- coverage
- snapshot
- visibility
- loudness
source: https://github.com/sightmap/sightmap/issues/40
---

Part 2 of the original visibility-integrity issue (part 1 split to [sightmap-0fb8.1](/sightmap/yaks/0f/sightmap-0fb8.1.md)). A blank SPA loading shell scores '0 interactive · 0 orphaned ✓' — the done-gate passes on an unrendered page, and 'capture' happily persists 0-interactive loading-screen snapshots as a view's baseline (Plane eval D9). Fix: (a) coverage's ✓/✗ status must not be ✓ when Total==0 (add a distinct empty mark + note); (b) snapshot exits non-zero on a 0-interactive page (ties to the exit-code contract, [sightmap-7375](/sightmap/yaks/73/sightmap-7375.md)); (c) coverage command counts empty captures as failures; (d) capture refuses to persist a 0-interactive snapshot unless --force. Origin: Plane eval D9.
