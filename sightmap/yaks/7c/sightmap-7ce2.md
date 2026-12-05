---
id: sightmap-7ce2
title: 'Investigate: does coverage penalize a view-listed / $ref''d component that is absent from some captures? (intent: ''can be there'', not ''always'')'
status: hairy
type: bug
priority: 2
created: '2026-08-25T02:33:44Z'
tags:
- coverage
- authoring
- skill-evaluation
---

Spun out of the faa7 herd (the `$ref` work, [sightmap-f971](/sightmap/yaks/f9/sightmap-f971.md)) to resolve the
report's follow-up **finding 3** separately from the doc guidance.

## The intent (design)
Every component listed in a view (or nested under one) represents something that
*can* be present on that view - NOT something that *always* will be. There is
currently **no way to express "always present"**; may be revisited later.

## The claim to check (finding 3, report-derived, currently UNVERIFIED)
The report says that `$ref`-ing a component into a view makes coverage EXPECT it
there: captures that don't include it get flagged `- 0 of N snaps` (and a scoped
child as `selector likely broken`), whereas a pure auto-global absent from a view
is silently fine. If true, that behavior is in TENSION with the intent above -
you'd be penalized for a `$ref`'d component that legitimately only *sometimes*
appears.

Note: the same report's finding 2 ("queries can't traverse hierarchy") was
verified FALSE, so treat finding 3 as unconfirmed until checked in code.

## What to determine
1. Does `$ref`-ing (vs leaving a component a pure auto-global) change how the
   union/multi-capture coverage attributes it to a view - i.e. does it start
   counting toward that view's dead-selector / `0 of N snaps` warning when absent
   from some of that view's captures? (Likely candidates: the match/expansion
   layer where `$ref` expands + the union-coverage "0 of N snaps" reporting;
   coverage.go itself is pure T1/T2/T3 and has no ref concept.)
2. If YES: is that desired? Per intent, a listed/`$ref`'d component absent from
   some captures should be FINE (it *can* be there). Options: (a) don't warn for
   sometimes-absent view/`$ref` components; (b) introduce a way to mark a
   component "expected-always" and only warn for those; (c) accept and document.
3. If NO (coverage does not penalize): finding 3 is simply wrong; record that and
   close - the f971 guidance ("$ref = can be present") already stands.

## Coordination
- Blocks nothing in PR 1: the `$ref` skill section (f971) ships the intent-
  correct guidance now and deliberately omits any "$ref implies must-be-present"
  claim. This yak owns the behavior question and any follow-on tool/skill change.
