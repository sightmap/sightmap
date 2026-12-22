---
id: sightmap-2acd
title: Library exports so consumers stop restating corpus rules
status: hairy
type: task
priority: 3
created: '2026-12-22T21:52:29Z'
tags:
- api
---

sightkick (and any other consumer of the Go library) re-derives rules the sightmap library already knows: a property index, route-parameter names, reserved request properties, URL-derived request properties, query comparison handling. Each child is one export or fix, after which the consumer deletes its copy. Split out of [sightmap-cd4b](/sightmap/yaks/cd/sightmap-cd4b.md).
