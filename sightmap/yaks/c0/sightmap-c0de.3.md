---
id: sightmap-c0de.3
title: PR 232 — review the collector-ctx simplification, fold into 216
status: shorn
type: chore
priority: 2
created: '2026-08-17T14:00:00Z'
depends_on:
- sightmap-c0de.2
tags:
- browser
---

PR 232 (`clint/collector-ctx-lifetime`, DRAFT) stacked on 216. Single commit
`29d95cc`: replace `stop chan` + `stopping bool` with one lifetime
context/cancel on Collector; all tab ctxs derive from c.ctx; drop the `stopping`
guard in attachTab; bound ListTabs/ConnectTab by c.ctx; swap runAttachedSession's
stopPoll chan for pollCtx with a shutdown guard; add fake-browser deadlock tests.

Review for correctness, confirm it builds+tests, decide whether draft is
intentional (assume not), and land together with 216 per the user's "merge with
216 if appropriate".

## Findings (2026-08-17)
- Builds + `go test ./browser/ ./cmd/sightmap/` pass on top of 216. Diff review:
  clean, correct simplification. Stop() now idempotent; stalled-poll hang fixed
  by making ListTabs/ConnectTab ctx-bound; two real fake-browser deadlock tests
  added; `stopping` guard correctly removed (concurrent-attach tab is born
  cancelled off c.ctx). No issues found.
- Now `isDraft: false` (undrafted), MERGEABLE, reviewDecision empty (needs a
  non-author approval).
- main is branch-protected (233 came back BLOCKED). Did NOT merge to main or
  rewrite the approved 216 branch. Recommend stacked landing: merge 216 first,
  then rebase 232 onto main (drop 216's merged commits) + approve + merge.
  Alternative offered to user: fold 232 into feat/browser-attach for a single PR.
