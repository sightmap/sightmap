---
id: sightmap-3ac5
title: 'Document children: (component hierarchy) in the authoring skill'
status: shorn
type: bug
priority: 1
created: '2026-08-25T01:40:34Z'
parent: sightmap-faa7
tags:
- skills
- docs
- authoring
source: https://github.com/sightmap/sightmap/issues/266
---

Add a "Component hierarchy" section to the `sightmap-authoring` SKILL teaching
the `children:` field. It is a real, spec'd, conformance-tested feature the skill
never introduces.

## What to cover
- Syntax: a component may carry a `children:` list of nested components
  (`spec/v1/schema.md` L77-82; SEP-0002 shape; conformance fixture 010).
- The payoff: a child selector is **scoped to the parent's subtree**, so it only
  has to be unambiguous WITHIN its parent, not globally. Worked example from the
  external run: on a page with 16 buttons, 14 inside `nav.rail`,
  `Sidebar > ChildBtn` with the generic child selector `button` matches exactly
  those 14. This shortens selectors and gives coverage + annotation, and the
  nested control is DRIVEN with a descendant component query (`Sidebar ChildBtn`
  - see the addressing note below).
- When to use it:
  - Sub-components that are only ever inside one container (brand, collapse
    button, new-chat, sign-out): nest them (`Sidebar > Brand` in YAML) with short
    relative selectors instead of top-level globals with long global selectors.
  - **Repeated-identical controls** (every row's Rescue button, a conversation
    row's overflow button, tree/gallery stars, card actions): nest the control
    under a discriminated parent row (in YAML: `ArchiveRow` with child
    `RescueButton`, child selector `button`). Address a specific instance with a
    descendant query carrying a predicate on the PARENT
    (`ArchiveRow[title="..."] RescueButton`) or an occurrence index
    (`ArchiveRow RescueButton#N`). The parent's discriminator DOES carry into a
    descendant query, so the identical leaf is addressable via its row.

## Relationship to sightmap-d5b0 (children genuinely helps)
d5b0 Thread 1 (PR #245) made a per-instance discriminator MANDATORY for any
selector matching >1 instance. `children:` + descendant component queries are a
real tool for exactly this: nest the repeated control under a discriminated
parent row, then address a specific instance with `Parent[disc="..."] Child` (the
ancestor predicate DOES carry into the query) or `Parent Child#N`. So the
row-level discriminator makes an otherwise-identical leaf addressable - the
ArchiveRescueButton case. Cross-link the children section and the d5b0 rule so an
agent hitting the rule is pointed at hierarchy + descendant queries.

VERIFIED (2026-08-25): component queries DO traverse hierarchy via the whitespace
descendant combinator, at any depth, including predicates on ancestors
(go/compquery: TestResolve_DescendantChain; grammar identical v0.26.1..HEAD; also
documented in the sightmap-browser skill). An EARLIER pass at this yak wrongly
claimed queries cannot traverse hierarchy, from the report's follow-up finding 2.
That finding is WRONG. The report's actual failures: (a) it used `>` which is
UNSUPPORTED (whitespace-descendant only; `>` is a parse error), and (b) it read
an AMBIGUITY error (repeated name -> candidate list + "add a predicate or #N") as
"no component" without disambiguating. Do NOT carry finding 2 into the skill or
upstream.

## Also fix the two orphaned mentions
The skill already SAYS "children in different parents with identical selectors"
(Step 1d/#4) and "deep-nesting warnings are expected" (Phase 3) without ever
defining `children:`. Once the section exists, make those references point to it.

## Load-bearing behaviors to document (from the refactor follow-up)
These three are load-bearing and currently undocumented; each needs a sentence
or two. A refactor to hierarchy + `$ref` (validate/lint clean, 0 orphaned across
10 states) raised T1 from ~13-57% to 40-100%, so this is the intended "good"
form - but authors will trip these without guidance:

1. **Scoping works by PREPENDING ancestor selectors** (a descendant combinator),
   recursively: a child's effective selector is `<parent-sel> <child-sel>`. This
   is why nesting enables short relative child selectors - but deep trees produce
   long selectors. A 4-level nest
   (`Sidebar > ConversationItem > Menu > MenuAction`) trips
   `lint [deep-nesting]: selector is deeply nested (>=4 levels)`. Document the
   depth budget and the **"promote singletons"** pattern: a globally-unique
   singleton descendant (e.g. the one open menu popover) should be promoted to a
   top-level component instead of nested deeply.
2. **Addressing a nested control uses the DESCENDANT combinator (whitespace),
   not `>`.** `Parent Child` targets a Child anywhere under Parent, at any depth;
   predicates on the ancestor work (`Parent[x=".."] Child`). Gotchas worth a line:
   `>` (direct-child) is NOT supported (parse error); a name matching several
   nodes returns an AMBIGUITY error listing candidates (not "no component") -
   disambiguate with a predicate or `#N`. Because ancestor predicates carry, a
   repeated leaf is addressable via its discriminated parent - reserve numeric
   snapshot ids for genuinely unnamed one-offs.
3. **Names are unique-per-parent, not global.** Two children named `Star` under
   different parents validate fine and show distinct breadcrumb paths in `search`
   (`TreeRow > Star`, `GalleryTile > Star`). Guidance: reuse generic child names
   freely for coverage, but keep UNIQUE names for anything you query.

## Notes
- Clarify in the coverage discussion that flat components already get T2 by DOM
  containment; `children:` is how you EXPRESS ownership in YAML and shorten child
  selectors - it is not required to reach 0 orphaned.
- Verify examples with `sel-probe` (child match counts are parent-scoped).

#### 2026-08-25T02:38:41Z

PR1 implemented: added '## Component hierarchy (children:)' to the authoring SKILL (syntax, parent-scoped/prepended selectors, owned + repeated-identical use cases, descendant-query addressing, depth-budget + promote-singletons, names unique-per-parent, not-required-for-0-orphaned). Cross-linked mandatory property rule #2 (identical-leaf case) and the two orphaned mentions (Step 1d duplicate-selectors, Phase 3 deep-nesting). go generate synced go/skills; build + drift clean. Uncommitted, pending review.

#### 2026-08-25T16:12:30Z

Shipped in PR #268 (https://github.com/sightmap/sightmap/pull/268), base main, Closes #266. Awaiting review.