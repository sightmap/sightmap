---
id: sightmap-d5b0
title: Repeated container components sharing one selector need a discriminating property
status: hairy
type: feature
priority: 2
created: '2026-08-18T19:00:00Z'
tags:
- authoring
- skill-evaluation
- coverage
---

When a single component selector matches N sibling instances (cards, list rows,
nav items, tabs…), and the component declares no property that varies per
instance, every instance collapses to an indistinguishable node in the component
path — destroying the addressability that is the whole point of naming it.

## Ground truth (SFDC Home, run-5)
`HomeCard: article.forceBaseCard` matches all 7 Home cards with no property. The
overlay shows every card as bare `[HomeCard]`. Yet each card HAS a distinct
header title (verified live): "All Sales - FY25 - Team Closed Won (CFQ)",
"Today's Events", "Key Deals - Recent Opportunities", "Recent Records", "Today's
Tasks", "My Approvals to Approve", etc. A `title` extract fully disambiguates
them. run-4 had exactly this (`DashboardCard` + `title`); run-5 regressed to no
property — so the skill isn't reliably enforcing it.

## Two threads (either or both)
1. **Skill (cheap, Bundle 1)**: authoring guidance — when one selector matches
   multiple sibling instances, REQUIRE a discriminating property (title / label /
   aria-label / key attr) so paths like `HomeCard[title^="Today"]` work. Frame it
   around addressability, and tie it to the existing container+child strategy.
2. **Tool (higher leverage)**: coverage/snapshot could FLAG a component whose
   matches are mutually indistinguishable (N>1 instances, identical resolved
   property set) — a "add a discriminator" nudge, the disambiguation analogue of
   the conflict/0-match warnings that already work well.

Distinct from a11e.2 (finding the selector at all); this is about making a
FOUND-and-named repeated component addressable.

---
▸ 2026-08-18 Thread 1 (skill) DONE (experiment/authoring-efficacy): authoring

SKILL "Property extraction principles" now has a SECOND mandatory rule — any
selector matching >1 instance must carry a per-instance discriminator (hooked to
the sel-probe match count). Thread 2 (a coverage/snapshot flag that FLAGS
mutually-indistinguishable repeated matches) still open. Efficacy TBD next run.

---
▸ 2026-08-18 Thread 1 (the mandatory discriminator skill rule) LANDED on main via

PR #245. Thread 2 (a coverage/snapshot signal that FLAGS mutually-indistinguishable
repeated matches) remains, deferred — NOT filed upstream yet (per Joel: wait on
tooling changes here). Moving to hairy: nothing actively shaving.

---
▸ 2026-08-25T01:42:25Z

Cross-link needed with new herd [sightmap-faa7](/sightmap/yaks/fa/sightmap-faa7.md) (child [sightmap-3ac5](/sightmap/yaks/3a/sightmap-3ac5.md), document children:). An external agent reports Thread 1's mandatory per-instance-discriminator rule pushed it to DROP repeated-identical controls to T2 (identical buttons cannot each carry a unique property). Component hierarchy is the resolution the rule never names: model as Parent > Child (parent row supplies the discriminator, child keeps a short parent-scoped selector). The children: skill section (3ac5) and this discriminator rule should reference each other.

---
▸ 2026-08-25T02:00:36Z

CORRECTION to my prior note: a refactor follow-up shows children: does NOT resolve this rule for query-addressability. Component queries are single-component and cannot traverse parent -> child (Parent Child / Parent > Child / Parent[x=..] Child all resolve to NO component), so the parent's discriminator does not carry into a query. children: complements this rule (short selectors + coverage + a queryable parent row) but does not dissolve it: a repeated-IDENTICAL leaf still needs its own unique name/property, or is reached by numeric snapshot id. Thread 2 (a tool signal for mutually-indistinguishable repeated matches) is thus still the real lever. See [sightmap-3ac5](/sightmap/yaks/3a/sightmap-3ac5.md) for the corrected cross-link wording.

---
▸ 2026-08-25T02:14:57Z

RETRACTION of my previous correction note: it was based on the report's follow-up finding 2, which I have now verified is FALSE. Component queries DO traverse hierarchy via the whitespace descendant combinator at any depth, and ancestor predicates carry into the query (go/compquery TestResolve_DescendantChain; grammar byte-identical v0.26.1..HEAD; documented in the sightmap-browser skill). So children: + a descendant query DOES make a repeated leaf addressable via its discriminated parent (Parent[disc=...] Child, or Parent Child#N). children: genuinely helps this rule. Thread 2 (a proactive tool signal for mutually-indistinguishable repeated matches) is still worthwhile, but children:/descendant-queries are a real authoring answer today. The agent's failures were using unsupported > and misreading an ambiguity error as no-match.

---
▸ 2026-09-07T01:54:36Z

Cross-link: tool-first authoring herd sites-be35 extends this from must-have-A-property to must-have-a-USEFUL-property. Concrete follow-up [sightmap-720d](/sightmap/yaks/72/sightmap-720d.md) (property purpose + revive Thread-2 lint: flag value==accessible-name / lone-text padding). Thread: sites-a67b.
