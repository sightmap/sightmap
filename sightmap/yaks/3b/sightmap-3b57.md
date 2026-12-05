---
id: sightmap-3b57
title: 'SEP: functional decomposition via multiple runtime matches (views/components/requests)'
status: hairy
type: feature
priority: 3
created: '2026-07-27T14:56:11Z'
tags:
- spec
- sep
- roadmap
---

Follow-up design exploration deferred out of f9b9. v0 forbids runtime decomposition (a URL resolves to one view, a DOM node to one component; extra matches are warnings — see f9b9). This yak captures the BIGGER question: should we intentionally allow multiple definitions to match a single runtime target, each contributing a different ASPECT? Example: a generic AppDialog component (matches a well-known dialog selector, models title:) AND a specific LoginDialog (captures the login's child components) both matching the same element, layering their details. Same idea could apply to views (base + mode overlay) and requests. KEY OBSERVATION: requests ALREADY do this ('all matches apply' in the spec) — so requests are the working proof-of-concept; the SEP is really 'extend the additive model to views/components, deliberately.' HARD QUESTIONS a full SEP must answer: precedence/merge of overlapping properties, memory, and children across matches; how snapshot renders a node with N identities; how component queries target one of N matches; how coverage (T1/T2/T3) accounts for multi-matched nodes; ordering/specificity semantics; how this interacts with the v0 conflict WARNINGS (opt-in decomposition must not fire the warning). Needs the full SEP process. Local for now; promote to a public SEP-tracking issue when we start drafting. Related: 2c50 (properties), ecc9 (macros).

#### 2026-07-27T15:24:37Z

MUST resolve two carried-over local decisions as part of this holistic design (not piecemeal): (1) route SPECIFICITY/override intent — is most-specific-wins-as-override an intended feature or an accidental foot-gun? This gates the v0 provisional view runtime-conflict warning (currently: warn on equal-top-specificity ties). (2) the requests 'all matches apply' additive model — align requests, views, and components under ONE coherent multi-match model rather than treating requests as a settled one-off.

#### 2026-09-02T03:10:44Z

Motivating example (from jetblue.com dogfooding): jetblue.com is TWO apps under one domain — a marketing Next.js app at / and an Angular booking SPA at /booking/**. components.yaml globals apply to every view, so marketing chrome 0-matches the booking views (noise). The clean model is multi-view co-matching: a MarketingChrome view and a BookingChrome view each matching their route set and COMPOSING their names/components, rather than a single most-specific-wins view + truly-global components. So 'route-scoped globals' is just a special case of this additive views/components model. Subsumes the former [sightmap-e24f](/sightmap/yaks/e2/sightmap-e24f.md) (slaughtered).

#### 2026-09-07T01:54:36Z

Cross-link: sites-be35 (tool-first sightmap authoring) frames structural identification from the tool-resilience lens. The low-risk property-discriminator slice (note staging step 2) is tracked as [sightmap-a9e0](/sightmap/yaks/a9/sightmap-a9e0.md), feeding this SEP. See sites-a045 + joel/notes/structural-identification.md.

#### 2026-09-07T02:54:57Z

STEER (JW, via sites-be35 / sites-a045, 2026-09): deprioritized to a WATCH-LIST. Working assumption is singular matches + properties-only for specificity; adopt additive multi-match / structural identity only if a use-case proves uniquely unsolvable with properties alone. Keep collecting motivating cases (jetblue two-apps composition is the strongest so far); don't invest in the SEP until one clears that bar.