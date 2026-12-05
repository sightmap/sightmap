---
id: sightmap-faa7
title: Authoring skill under-teaches the component model (hierarchy + refs) and points to docs that do not ship
status: shorn
type: feature
priority: 1
created: '2026-08-25T01:40:27Z'
tags:
- skills
- docs
- authoring
- skill-evaluation
---

Umbrella for a batch of authoring-skill CONTENT defects surfaced by an
external cold-start authoring pass (calcifer/"hearth" web UI, `sightmap` CLI
v0.26.1, Linux). The agent produced a corpus that passes `validate`/`lint` with
0 orphaned everywhere but is **flat**: no `children:` hierarchy and no `$ref`
cross-view references. Root cause is not the tool — both features are fully
supported and spec'd — it is that the `sightmap-authoring` SKILL never teaches
them, and the "further reading" it defers to for the component model does not
ship with the installed skill.

## Why this matters (the reason it's P1)
An agent following the skill faithfully will NEVER discover hierarchy or refs.
This is corroborated by our own efficacy runs: run-5/6/7 (see [sightmap-e7c2](/sightmap/yaks/e7/sightmap-e7c2.md)) all
independently converged on flat corpora (globals hoisted to root; repeated
cards modeled as one component keyed by an attribute, never as parent -> child).
Four+ measured cold starts + this external run all went flat -> the skill is
**structurally steering agents flat**, under-using the tool and undermining
authoring effectiveness. The efficacy experiments optimized property discipline
and coverage honesty but never noticed the missing hierarchy/ref vocabulary.

## Verified against the source (not taking the report on faith)
- `spec/v1/schema.md`: Component has a `children:` field (L77-82) and a
  "Component references" `$ref` subsection (L97-117).
- `$ref` is SEP-0002; conformance fixtures 010-component-ref,
  011-component-ref-unresolved (dangling -> `ref-unresolved` error),
  012-component-ref-circular. `children:` appears in fixtures 010/012/017 and
  SEP-0001 (`dependencies` apply "at every depth including recursive children").
- The SKILL: `$ref` -> ZERO occurrences. `children:` -> mentioned twice but only
  in ways that PRESUPPOSE knowledge ("children in different parents with
  identical selectors"; "deep-nesting warnings are expected") - never introduced,
  never shown, parent-scoping payoff never explained.

## Children
- .1 ([sightmap-3ac5](/sightmap/yaks/3a/sightmap-3ac5.md)) Document `children:` (component hierarchy) - HEADLINE
- .2 ([sightmap-f971](/sightmap/yaks/f9/sightmap-f971.md)) Document `$ref` (cross-view component references)
- .3 ([sightmap-3ef5](/sightmap/yaks/3e/sightmap-3ef5.md)) Fix dead "further reading" pointers (the mechanism by
  which the model docs, where children/$ref live, were unreachable)
- .4 ([sightmap-5cd1](/sightmap/yaks/5c/sightmap-5cd1.md)) Batch minor content gaps (memory shape, route matching,
  class-selector contradiction)

## Related existing yaks (pulled in, not duplicated)
- [sightmap-d5b0](/sightmap/yaks/d5/sightmap-d5b0.md) - the mandatory per-instance-discriminator rule (Thread 1
  landed, PR #245). The external agent reports this very rule "bit" it on
  repeated-identical controls; `children:` (parent supplies the discriminator,
  child stays addressable with a short relative selector) is the idiomatic
  resolution the rule never mentions. .1 must cross-link the two.
- [sightmap-6689](/sightmap/yaks/66/sightmap-6689.md) - browser-start doc/skill gaps. Item 1 there ("browser start is
  a FOREGROUND daemon ... in a non-interactive shell it must be backgrounded or
  it blocks/gets reaped") is the root cause of the external run's
  network/console-unreachable friction (in-process :7891 server dies with the
  reaped daemon while detached Chrome/CDP :7892 survives; `browser status` only
  probes CDP so it falsely reports healthy). That is an ENVIRONMENT/process
  artifact, not a Linux tool bug - kept in 6689's domain; a note about the
  status false-healthy gap was appended there.
- [sightmap-e7c2](/sightmap/yaks/e7/sightmap-e7c2.md) - authoring-efficacy experiments; provenance/methodology for
  validating these skill edits with a measurement run.

## Acceptance
- children + $ref each have their own skill section with syntax + worked example
  + editorial guidance; the two passing-mention references now resolve to real
  content.
- "Further reading" pointers resolve in an INSTALLED skill (or the essential
  content is folded into SKILL.md).
- Ideally: one efficacy measurement run (per e7c2) shows an agent now produces
  hierarchy/refs where appropriate, not a flat corpus.

Source note: findings originate from an external run; SFDC/third-party specifics
stay private per the a11e/e7c2 convention - peel scrubbed individual upstream
issues per landed change if/when pushed.

#### 2026-08-25T02:00:41Z

Follow-up test run (agent refactored a corpus to hierarchy + refs): validate/lint clean, 0 orphaned across 10 states, T1 rose from ~13-57% to 40-100% -- confirms hierarchy + $ref are the intended good form and materially improve annotation. It also surfaced load-bearing, undocumented subtleties now folded into the children (3ac5) and $ref (f971) children: (a) child selectors are ancestor-prepended descendant combinators -> depth budget + promote-singletons; (b) component queries are single-component / non-traversable -> nesting does NOT make a leaf query-addressable (corrects the earlier children-vs-d5b0 framing); (c) names are unique-per-parent; (d) globals are auto-global without $ref; (e) $ref makes coverage EXPECT the component in that view (so $ref the persistent shell, not transient overlays). No new child yaks needed -- herd stays at 4.

#### 2026-08-25T02:15:04Z

INVESTIGATION (2026-08-25): the follow-up's finding 2 ('component queries are not traversable in a query') is FALSE and must NOT go upstream or into the skill. Verified against go/compquery (parse.go + compquery.go + compquery_test.go) and the shipped sightmap-browser skill: queries traverse hierarchy via the whitespace descendant combinator at any depth, with ancestor predicates (Parent[x=..] Child) and #N occurrence disambiguation; grammar is byte-identical between tag v0.26.1 (the agent's version) and HEAD. The report's real issues were (a) using > (unsupported; whitespace-descendant only -> parse error) and (b) reading an ambiguity error (candidate list + 'add a predicate or #N') as 'no component'. Corrected 3ac5, f971, and the d5b0 note accordingly. Remaining follow-up findings: 1 (ancestor-prepend + deep-nesting lint) and 4 (names unique-per-parent) are consistent with code; 5 (auto-global + idempotent ) consistent with spec/fixture 010; 3 ( coverage-expectation) is report-derived - attestation intent is SEP-0002-grounded but the exact emission needs code confirmation. Net: the pre-follow-up framing (children makes owned/repeated controls addressable) stands.

#### 2026-08-25T02:34:41Z

PR PLAN (decided): PR 1 = children: + $ref guidance together (issue #266), rolled into SKILL.md as self-contained content (no reliance on external files); also folds a one-line sightmap-browser note that > is not a valid combinator (whitespace-descendant only). PR 2 = self-contained Further-reading fix (#267, 3ef5): roll the important model bits into SKILL.md; if the file needs decomposing it must stay in the skill dir. PR 3 = minor batch (5cd1). Decision on finding 3: ship intent-correct $ref guidance now ('a listed/$ref'd component CAN be present, not always; no way to express always'); the coverage-expectation behavior question is spun out to [sightmap-7ce2](/sightmap/yaks/7c/sightmap-7ce2.md). Remember: every skill edit = edit skills/<name>/SKILL.md then 'go generate ./skills/...' from go/ and commit go/skills/ too (CI fails on drift).

#### 2026-08-25T16:12:31Z

PRs up and stacked: #268 (3ac5+f971 -> #266, base main) and #269 (3ef5 -> #267, stacked). GitHub stack #270. Both carry patch changesets; go/skills regenerated (no drift); go build passes. 5cd1 (minor batch) not yet started; 7ce2 (coverage-expectation) spun out. All awaiting review.

#### 2026-08-25T18:39:56Z

Full stack up: #268 (children/$ref -> #266) <- #269 (further-reading -> #267) <- #271 (minor batch, no issue). GitHub stack #270. NOTE: 'gh stack link' cascade-rebased the two lower branches onto a newly-advanced main and left the top branch drifted (7-file diff); recovered via git rebase --onto + force-with-lease. All three PRs now correctly scoped, sign-offs preserved, changesets present. Herd children all in review; remaining open: 7ce2 (coverage-expectation investigation, not a PR yet).

#### 2026-08-25T22:14:08Z

CLOSING: all four children landed on main via the stacked PRs #268 (children/$ref -> #266), #269 (further-reading -> #267), #271 (memory/route/class). Skill now teaches the component model (children:, $ref), is self-contained (dead go/README.md + docs/reference.md pointers removed), and documents memory shape + route matching + class-selector nuance. Standalone follow-up [sightmap-7ce2](/sightmap/yaks/7c/sightmap-7ce2.md) owns the $ref coverage-expectation question (kept open by design). Nothing else outstanding.