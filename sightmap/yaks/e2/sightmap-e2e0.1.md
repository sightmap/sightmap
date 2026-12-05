---
id: sightmap-e2e0.1
title: PR 216 — verify/resolve conflict-with-main + validate merged result
status: shorn
type: bug
priority: 1
created: '2026-08-17T18:00:00Z'
tags:
- browser
---

GH UI says 216 conflicts with main; local trial-merge of origin/main into
origin/feat/browser-attach (7b1d720) is CLEAN (collector.go + collector_test.go
auto-merge, no conflicted files). Likely stale GH mergeability (UNKNOWN + 503s).

BUT both sides heavily edited collector.go (main: 233 dedupe networkIndexByReqID
+ 229 body headers; 216: 232 ctx refactor + wg.Add fix), so a clean textual
merge could be semantically broken. Action: perform the merge, `go build` +
`go test ./browser/ ./cmd/sightmap/`, and only then decide whether to push a
server to refresh the UI or leave for the user to click merge.

## Update 2 (2026-08-17): merge-commit vs rebase-merge policy
GH UI said "cannot be rebased due to conflicts". Root cause: repo has
mergeCommitAllowed=false (only rebase+squash). My earlier fix merged main INTO
216 (merge commit 6e117b2), which can't be rebase-merged — GH replays the
pre-merge commits onto new main and hits the collector.go conflicts the merge
had resolved. Fix: linearize. Force-pushed the rebased-onto-main history
(d66dbef: 3 commits on 16140eb, no merge commit, byte-identical to 6e117b2,
green). origin/main is now an ancestor of feat/browser-attach -> rebase-mergeable.

MISTAKE (local-only, recovered): the working copy is shared with the user, who
had left HEAD on clint/embed-browser-js between turns. I assumed feat/browser-attach
and ran `git reset --hard d66dbef`, clobbering the LOCAL clint/embed-browser-js
ref. origin was untouched (never pushed it); restored local from
origin/clint/embed-browser-js (d9737aa). LESSON: always `git branch --show-current`
before any reset/force op in this shared clone.

Final: feat/browser-attach = d66dbef (local==origin, linear, rebase-mergeable). DONE.
