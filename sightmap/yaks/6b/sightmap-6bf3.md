---
id: sightmap-6bf3
title: Worked examples catalog (semantics test-bed)
status: hairy
type: task
priority: 1
created: '2026-08-22T14:37:49Z'
parent: sightmap-ba02
tags:
- design
- signals
---

Living catalog of worked signal examples: each with rule YAML, a concrete input trace, and expected emissions. The shared test-bed that keeps the other ba02 yaks honest. Lives at .yaks/scratch/signals-examples.md (gitignored scratch).

#### 2026-08-22T15:54:28Z

Catalog now covers EX1-6 under the continuous-eval/emit-once model; EX4 corrected (area closer is a where-binding 'away', not until) and EX6 corrected (needs elapsed gate). Grammar companion at signals-grammar.md. TODO: EX7/EX8 to exercise sum/avg and ~ regex.