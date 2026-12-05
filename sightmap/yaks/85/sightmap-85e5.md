---
id: sightmap-85e5
title: 'Review: sightmap route matching and scoring fixes (#528, #529)'
status: shorn
type: task
priority: 2
created: '2026-11-05T19:01:14Z'
tags:
- review
---

Two small, independent changes from Chandler, both based on `main`, both opened Oct 30 with no human review yet.

- `sightmap#528`: a page URL with no leading `/` is a page name, so view routes match slashless names. Adds SEP-0027 (Draft), a conformance fixture, and a matcher change.
- `sightmap#529`: spec clarification that a mixed wildcard segment (`*-settings`) scores as a literal, so a catch-all ties an exact route and declaration order decides. No behavior change.

Both regenerate `docs/reference/schema.md`, so whichever merges second needs it regenerated. jurassix has a review comment on `#528`.

#### 2026-11-10T12:56:08Z

*review-watch*

Both children are done: #528 and #529 were reviewed and shorn on Nov 10. Both PRs are still open on GitHub (#528 awaits review, #529 is approved), so this closes the review work, not the PRs. Closing the umbrella.

#### 2026-11-10T12:56:09Z

*review-watch · kind: move · from: hairy · to: shorn · thread: ksQQQF0WyHZFQF-3uWq-6LEkzZLOAEHZLpIBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shorn