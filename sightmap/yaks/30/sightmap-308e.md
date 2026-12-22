---
id: sightmap-308e
title: 'wait-for --url: consider the view route-pattern language (or a --route flag)'
status: dead
type: feature
priority: 2
created: '2026-07-28T14:50:32Z'
tags:
- browser
- wait-for
- cli
---

wait-for --url is currently a plain substring match on the full URL (strings.Contains). Idea: let it accept the same route-pattern language view definitions use (MatchRoute: **, *, :param, trailing-slash-normalized), for less-brittle URL waits. MatchRoute is already exported so the wiring is trivial, BUT it's a semantic change with edge cases to decide, not a drop-in: (1) route matching is ANCHORED full-path, not substring — '/browse/' would need to become '**/browse/**'; (2) it matches url.Path only, so QUERY STRINGS drop out — this breaks waiting on auth bounces like '/?next_path=/gnusto/' which work today via full-URL substring; (3) host drops out too. Open questions: redefine --url vs add a distinct --route flag (overlaps conceptually with --view, which already route-matches named views); match path-only or path+query; keep a substring escape hatch. Note the pattern-based need is largely already served by --view (named route patterns) and --component (rendered content), so this is a narrower niche. Deferred from PR #84; --url's substring semantics were clarified in the docs there.

#### 2026-12-22T21:50:58Z

*yak-tidy-2212*

Obviated: `expect --url` already globs the path. Where `wait-for` and `expect` settle is decided on [sightmap-afb5](/sightmap/yaks/af/sightmap-afb5.md).

#### 2026-12-22T21:50:58Z

*yak-tidy-2212 · kind: move · from: hairy · to: dead · thread: ksQQra4Mqt-1RaqlOPxk4d5HZJLOAMg8P5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> dead
