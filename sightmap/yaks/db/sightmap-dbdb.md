---
id: sightmap-dbdb
title: 'device has no expect or get: a driver polls whole snapshots to wait for a state or read a property'
status: hairy
type: task
priority: 3
created: '2026-12-09T22:58:43Z'
parent: sightmap-cd4b
tags:
- device
- agent-pilot
---

Found building a device backend for sightkick signals (sightkick-084c), main@4d397623.

`sightmap browser` has `expect QUERY --prop K=V [--gone] [--timeout-ms|--for|--not-before]` and `get QUERY --props a,b --limit N --count`. `sightmap device` has neither, so a driver that must wait for "ItemCount[count=3]" within 2 s, or read a property off every match, has to loop on `snapshot --json` and walk `result.tree` for nodes with `component` and `props`. That works (a snapshot answers in ~0.13 s and the tree carries component and props per node), but every consumer re-implements the loop, the predicate operators (=, ^=, *=, !=, ordering, `[x=""]` meaning absent), --gone, --for (holds continuously) and --not-before, and gets a different timeout message from browser expect.

Wanted: `device expect` and `device get` with the browser commands flags and messages, so a backend maps onto either tool by switching the command word.
