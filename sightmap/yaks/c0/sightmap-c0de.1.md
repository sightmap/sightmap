---
id: sightmap-c0de.1
title: PR 233 — rebase onto main, drop the duplicated PR-212 commit
status: shorn
type: chore
priority: 2
created: '2026-08-17T14:00:00Z'
tags:
- browser
---

PR 233 (`feat/devtools-property-annotation-follow`) is CONFLICTING because it
was branched off PR 212 pre-merge and still carries a duplicate copy of it.

Plan: `git rebase --onto origin/main 4063b45 <branch>` to replay only the two
real commits (`e87d0dc`, `1bbc4a1`). Verified `4063b45` and main `c829831` have
identical trees, so the replay should apply cleanly. Force-push with lease.

Open question: does the dedupe refactor warrant its own changeset? (212's
changeset already landed and must NOT be re-added.)
