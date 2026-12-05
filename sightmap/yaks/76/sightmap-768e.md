---
id: sightmap-768e
title: browser wait-for --component times out on multi-match component queries (ambiguity treated as not-yet-matched)
status: shorn
type: bug
priority: 2
created: '2026-09-05T03:11:29Z'
tags:
- browser
- wait-for
- cli
source: https://github.com/sightmap/sightmap/issues/387
---

From GitHub issue sightmap/sightmap#387 (Chip). @sightmap/sightmap@0.31.1, Chrome for Testing 151.

'sightmap browser wait-for --component X' times out whenever X matches more than one node on the page -- even though 'snapshot' matches all instances from the same corpus on the same page, and narrowing X to a single node (property predicate or #N occurrence) matches instantly. 'wait-for --selector' with the same multi-match raw CSS returns immediately, so it's specific to --component. Deterministic on a fully settled page.

Likely cause: the component-query engine's ambiguity result ('several match' -- a distinct error from 'no such component') is treated by wait-for as 'not matched yet', so it polls to timeout. Bites hardest on repeated list rows, which by the authoring rules always match many nodes.

Expected: wait-for --component should treat 'several match' as MATCHED -- multiple matches is proof the component is on the page, which is what the caller is waiting for. Failing that, the timeout message should say the query was ambiguous and name the candidates, the way the interaction commands already do (cf. [sightmap-d179](/sightmap/yaks/d1/sightmap-d179.md) on --component grammar/help).

Consumer impact (keep the linkage abstract; fix lives here in sightmap): a downstream tool-runtime 'wait_for' step compiles to this command, so the natural list-row authoring (wait for the row component) always times out with ok:false and a message that reads like the page never loaded; narrowing to '#0' makes the identical step pass, with no hint that ambiguity rather than absence was the problem.

#### 2026-09-05T03:21:47Z

PR open: sightmap/sightmap#394 (fix/wait-for-component-multi-match, base main, 'Fixes #387'). wait-for --component now uses a new compquery.Present (>=1 match, #N bounds-aware) instead of the strict single-node Resolve; Resolve untouched so click/fill/hover keep strict single-target semantics. TestPresent added. Timeout ambiguous-vs-absent message deferred as follow-up. CI: build+test pending, MERGEABLE. -> shorn on merge.

#### 2026-09-06T23:01:39Z

Shorn: PR #394 merged to main (merge 6d2b95c) 2026-09-05. wait-for --component now treats multi-match as present (compquery.Present); Resolve untouched. Ambiguous-vs-absent timeout message left as an optional follow-up.