---
id: sightmap-fd94
title: 'Corpus-semantics loudness: warn on silent corpus conflicts'
status: shorn
type: task
priority: 2
created: '2026-07-27T03:30:02Z'
tags:
- loudness
- corpus
- validate
source: https://github.com/sightmap/sightmap/issues/65
---

Umbrella for the corpus-semantics silent failures surfaced by the Plane 0.15.5 eval (companion to the runtime loudness arc 0fb8, which is done). Runtime failures are loud; corpus-definition conflicts are silently accepted and can corrupt matching, which poisons agents that trust the map. See children. Public: sightmap/sightmap#65.
