---
id: sightmap-e100.8
title: Re-create in-flight branches on new base
status: shorn
type: chore
priority: 2
created: '2026-07-22T14:15:00Z'
parent: sightmap-e100
depends_on:
- sightmap-e100.4
tags:
- merge
---

Reconstruct the two active CLI branches as fresh branches off the go-import commit,
carrying their not-yet-merged delta (diff vs old cli/main): `feature/convergence`,
`feature/view-access`. Old private repos retain full history for forensics. SEP-0003
draft lands on main (not a branch).

---
shorn 2026-07-22: Recreated both branches off current main (56a04eb, the CI commit) rather
than the go-import commit — they only touch go/ and are better based on full main. Extracted
each branch's single-commit delta from cli, relocated under go/ + rewrote module path.
feature/convergence (33a9552): capture/punch stack + completeness docs + extension changes
(20 files); go build + full go test pass. feature/view-access (46c8414): view-coverage cmd
+ access proposal (3 files); build + cmd test pass. Both gofmt-clean. cli restored to main.
