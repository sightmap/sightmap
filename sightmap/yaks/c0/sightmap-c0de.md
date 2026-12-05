---
id: sightmap-c0de
title: In-flight PR conflict resolution + stacked-PR review sweep
status: shorn
type: chore
priority: 2
created: '2026-08-17T14:00:00Z'
tags:
- browser
- prs
---

Coordinating a batch of in-flight PRs in sightmap/sightmap after PR 212
(feat/devtools-property-annotation) merged to main.

## Topology (from `gh pr list` + base refs)

- PR 233 `feat/devtools-property-annotation-follow` <- main  (CONFLICTING)
  - Carries an *older duplicate* of merged PR 212 (`4063b45` == main `c829831`,
    identical trees) + 2 real commits (`e87d0dc` dedupe requestId lookup,
    `1bbc4a1` drop stale comment). Fix = rebase onto main dropping the dupe.
- PR 216 `feat/browser-attach` <- main  (approved by nrodd + jurassix)
  - GH API says MERGEABLE; last commit already merged main in. Nathan nit:
    spec/v1/schema.md:562 + generated docs/reference/schema.md:573 "can be
    updated now that things are implemented" => check for a missed generate step.
  - PR 232 `clint/collector-ctx-lifetime` <- feat/browser-attach (DRAFT, likely
    unintentional). One commit: replace stop-chan + `stopping` flag with a single
    lifetime context/cancel. Clint: "simplification that should allow us to drop
    the stopping flag". Review + fold into 216 if appropriate.
- PR 225 `fix/selectors-through-shadow` <- main  (took a FORCED UPDATE on fetch)
  - Stack: 225 -> 234 -> 236 -> 237 -> 238 (all Clint, all MERGEABLE). Review +
    summarize the stack, flag issues. (Review-only unless asked to land.)

## Notes
- Yaks are local-only here (.yaks gitignored) — do NOT commit yak files or
  reference IDs in commits/PRs.
- DCO: all commits signed off (`git commit -s`).
