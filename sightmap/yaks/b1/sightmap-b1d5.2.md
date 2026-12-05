---
id: sightmap-b1d5.2
title: PR 225 stack — fix the doc-sync check failure
status: shorn
type: bug
priority: 1
created: '2026-08-17T16:00:00Z'
tags:
- docs
---

The 225 stack (rebased onto new main after 233/229 landed) is failing the
docs schema-sync check (docs.yml: docs/reference/schema.md must equal the output
of `node docs/scripts/sync-spec.mjs` from spec/v1/schema.md).

225 edits spec/v1/schema.md (5 lines). Likely the generated docs/reference/
schema.md wasn't regenerated after that edit (or after the rebase). Repro by
running the sync script on the branch and checking for drift; commit the
regenerated file at the point in the stack where the spec change lives (225).

## Done (2026-08-17)
Root cause confirmed: 225 edited spec/v1/schema.md (shadow-DOM note + 2 table
rows) without regenerating docs/reference/schema.md. Fixed: regenerated + committed
on 225 (dce1d57), then cascade-rebased the regen up the stack:
  225 dce1d57 -> 234 cd5d1cd -> 236 e73d921 -> 237 073ec8d -> 238 b968791
Each upper rebase added ONLY docs/reference/schema.md (verified delta). Invariant
holds; doc-sync regenerates clean at 238; go build+tests green at top.

MISHAP (recovered): on the first 236 rebase I passed the wrong upstream (236's
own tip 9c572bc instead of its base 295174c), which collapsed 236 onto 234 and
I force-pushed that broken state. Recovered immediately from the local 9c572bc
object: reset + correct rebase + force-push. 236 therefore took two force-pushes;
if CI ran on the bad intermediate it would have shown 236 missing its commit.
