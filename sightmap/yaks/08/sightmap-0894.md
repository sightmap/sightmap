---
id: sightmap-0894
title: 'wait-for --component timeout message: distinguish ambiguous (>1 match) from absent — name the candidates'
status: hairy
type: task
priority: 3
created: '2026-09-06T23:07:49Z'
tags:
- browser
- wait-for
- cli
- loudness
---

Follow-up to #387 / PR #394. The functional bug is fixed: wait-for --component now treats a multi-match as PRESENT via compquery.Present, so the common list-row wait no longer times out. Deferred nicety (scoped out of #394 to avoid threading state through the poll loop): when wait-for --component genuinely DOES time out, its message is still indistinguishable from 'component absent'. It should distinguish 'ambiguous -- N candidates matched (e.g. DeployRow x12); narrow with a predicate or #N' from 'never matched', the way the interaction commands (click/fill/hover via compquery.Resolve) already name candidates on ambiguity. Requires carrying candidate / last-seen-match info out of the polling loop.

General principle (per user, worth encoding broadly): the clearer and more semantic our error messages, the more effective the whole system -- an agent that reads 'ambiguous: 12 DeployRow candidates' self-corrects (add a discriminator), whereas 'timed out waiting for DeployRow' sends it chasing a non-existent page-load problem. A sibling error-legibility effort exists in the downstream tooling layer (kept abstract here; no cross-repo dep).
