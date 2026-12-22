---
id: sightmap-b7e2.8
title: 'Message defs can''t carry tags: — SEP-0004 + library gap'
status: shorn
type: feature
priority: 2
created: '2026-08-13T21:38:35Z'
tags:
- runtime-evaluation
- spec
source: https://github.com/sightmap/sightmap/issues/228
---

SEP-0004's Tags section blesses an optional tags: string[] on components, views, and requests — but NOT messages. MessageDef / MessageMatch have no Tags field, so an exception/console def can't participate in cross-cutting classification.

Messages are a prime tag target: an uncaught exception is the single most valuable 'defect'/'flaky' label site. The resolution rule is trivial and already precedented — messages are 'all matches apply / surface ambiguity', so tag resolution = union across every matching message def, identical to the Request row of the SEP-0004 table.

Two moves:
  1. Spec: SEP-0004 addendum adding Message to the tag-bearing entities, with the union-across-matching-defs rule (mirrors Request). Add the Message row to the resolution table + schema.md messages section + messageProperty-adjacent tags: field in sightmap.schema.json.
  2. Library: MessageDef.Tags + MessageMatch.Tags, plus loader / validate / unknownfields wiring (mirror the request-tags plumbing).

Additive and open-vocabulary. Downstream consumers then union message tags into their signal tags symmetric with requests/components (until this lands, messages contribute names only).

#### 2026-12-22T21:50:39Z

*yak-tidy-2212*

Already fixed upstream: SEP-0016 (#473) and its implementation (#479): messages carry tags, unioned per record. Found in a triage of open browser yaks against v0.43.0 (code inspection).

#### 2026-12-22T21:50:40Z

*yak-tidy-2212 · kind: move · from: hairy · to: shaving · thread: ksQQra4Mqt-1RaqlOPxk4d5HZJLOAMg8P5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-12-22T21:50:41Z

*yak-tidy-2212 · kind: move · from: shaving · to: shorn · thread: ksQQra4Mqt-1RaqlOPxk4d5HZJLOAMg8P5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: shaving -> shorn

#### 2026-12-22T21:50:41Z

*yak-tidy-2212 · kind: change · section: none*

No user-facing change.
