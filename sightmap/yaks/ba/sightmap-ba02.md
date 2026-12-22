---
id: sightmap-ba02
title: Wrangle SEP-0007 into a generalized signal-emission system
status: dead
type: task
priority: 2
created: '2026-08-21T21:34:58Z'
---

References:
- https://github.com/sightmap/sightmap/issues/159
- https://github.com/sightmap/sightmap/blob/main/spec/seps/0007-signals.md

[range-signals-design](sightmap-ba02/range-signals-design.md)

#### 2026-09-10T17:14:09Z

*Joel Webber*

Consolidated design synthesis + open questions for the range-signals work (points→roll-ups→areas, unified rule shape). Low-exposition, example-dense; companion to the branch docs in spec/seps/draft/.

#### 2026-12-22T21:45:08Z

*yak-tidy-2212*

Obviated (Joel, 2026-12-22): behavioural signals now live in sightkick, as a layer over the corpus, not in the sightmap spec. sightkick's signals notation (patterns over typed events and states, captures, `where:`, bounded absence with `without:` and `end: session`, timing anchors) covers what these design yaks were exploring, and keeping it out of the spec is the separation downstream consumers want: the sightmap describes the site's structure only.

The notes on these children stay as prior art. Slaughtering the open family. What happens to the `signals:` subset already in v1 (name/ref/tags, from SEP-0007's partial ship) is a separate question, filed on its own yak. GitHub issue #159 is untouched.

#### 2026-12-22T21:45:09Z

*yak-tidy-2212 · kind: move · from: hairy · to: dead · thread: ksQQra4Mqt-1RaqlOPxk4d5HZJLOAMg8P5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> dead