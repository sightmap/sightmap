---
id: sightmap-e2e0.2
title: PR 236 — reopen + retarget to main (base branch was deleted)
status: shorn
type: bug
priority: 1
created: '2026-08-17T18:00:00Z'
tags:
- browser
---

236 (clint/embed-browser-js) CLOSED because its base clint/deepquery-shadow-order
(234) was deleted when 234 merged. Head branch still exists (237 bases on it).

Plan: confirm 236's remaining unique commit merges cleanly onto main, reopen 236,
retarget base -> main. Then the rest of the stack (237 base=clint/embed-browser-js,
238 base=clint/compose-embedded-js) stays intact above it. Verify 237/238 still
sit cleanly. Do NOT rebuild the stack unnecessarily; least-surprise for Clint's
branches.

## Status (2026-08-17) — git side DONE, GH API side BLOCKED
Root cause: 225+234 merged to main with NEW hashes (rebase-merge), so the stack
branches carried duplicate old copies of 225/234 -> conflicts. Reparented the
whole remaining stack onto main, one unique commit each, all conflict-free:
  main -> 236' d9737aa -> 237' caec0b0 -> 238' b9... (66528b9)
  clint/embed-browser-js   = d9737aa (force-pushed)
  clint/compose-embedded-js= caec0b0 (force-pushed)
  clint/prettier-format-js = 66528b9 (force-pushed)
Validated at top: doc-sync clean, go build+tests pass, jest 55/55.

REMAINING (blocked on GitHub GraphQL 503s — do when API recovers):
1. gh pr edit 236 --repo sightmap/sightmap --base main
2. gh pr reopen 236 --repo sightmap/sightmap
   (236's head clint/embed-browser-js already points at the reparented d9737aa.)
3. Sanity: 237 base should be clint/embed-browser-js, 238 base
   clint/compose-embedded-js (unchanged — no edit needed).
4. If the native gh stack (#235) is used, relink after reopen:
   gh stack link <bottom..top by PR#/branch>  (manual-git lane; do NOT use the
   web "add to stack" button per the stacked-PR skill).
User asked to stop retrying the API.

## Resolution (2026-08-17): replaced 236 with a fresh PR #239
216 merged (main now has the --attach/ctx commits). 236's branch
clint/embed-browser-js (d9737aa) still merges cleanly onto new main, so opened
PR #239 (head clint/embed-browser-js -> base main), mirroring 236's title/body.
239 is OPEN + MERGEABLE. 236 stays closed/abandoned.

## New blocker for the rest of the stack (237/238)
Repo settings: mergeCommitAllowed=false, defaultMergeMethod=REBASE,
deleteBranchOnMerge=TRUE. 237 + 238 are still locked in native stack #235:
`gh pr edit 237/238 --base main` -> "Cannot change the base branch because the
PR is part of a stack." So merging 239 deletes clint/embed-browser-js and will
likely AUTO-CLOSE 237 (exactly how 234's merge closed 236), then 238.

Can't retarget (stack lock) and won't run gh stack sync/rebase blind. Path
forward needs the human to dissolve/unlink native stack #235 (web UI "unstack",
or `gh stack` in an interactive TTY — gh stack needs a TTY here since main is in
multiple stacks). Once 237/238 are plain PRs, I retarget them to main + rebase
each to drop already-merged commits, and they land 239->237->238.
Alt (no stack touch): merge 239, let 237 auto-close, recreate it as a fresh
PR like 239, repeat for 238.

## Update: API recovered, but 236 now blocked by the native stack object
GraphQL is healthy again (viewer/pr-view calls succeed). The reopen/retarget is
NOT blocked by the outage anymore — it is blocked by the native gh stack (#235):
- `gh pr edit 236 --base main` -> "Cannot change the base branch because the PR
  is part of a stack."
- `gh pr reopen 236` -> "Could not open the pull request" (base branch deleted).
- `gh stack view` -> needs interactive TTY (main is in multiple stacks).
237 + 238 are OPEN and correctly based on the reparented branches; only 236 stuck.

Deliberately did NOT run gh stack sync/link/rebase (cascade force-push risk on
Clint's branches). Options for the human to finish 236 (branch already reparented
= d9737aa, green):
  A. Web UI: reopen 236 + change base to main (UI often detaches/retargets
     gracefully). Preserves the PR thread. Try first.
  B. Interactive terminal: gh stack checkout <235|branch>; detach/relink; then
     gh pr edit 236 --base main && gh pr reopen 236.
  C. Just open a NEW PR clint/embed-browser-js -> main and leave 236 closed
     (branch is already correct + green). Loses 236's thread but unblocks now.
Note: the native stack isn't required to merge — once 236 is open against main,
236/237/238 can be merged in order as ordinary PRs.

#### 2026-08-18T15:13:13Z

Shorn: objective met. #236 stayed closed but its work reached main re-created as #239, with #237 + #238 merged on top. The embed-js extraction/composition/prettier stack is fully on main.