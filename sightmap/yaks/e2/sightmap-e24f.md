---
id: sightmap-e24f
title: 'No route-scoped globals: components.yaml globals 0-match a second app under the same domain'
status: dead
type: idea
priority: 3
created: '2026-09-02T01:27:37Z'
parent: sightmap-5a89
tags:
- coverage
---

jetblue.com is TWO apps (marketing Next.js at /, Angular booking SPA at /booking/**) in one corpus. components.yaml globals apply to EVERY view, so the marketing chrome (MainNav/footer/etc.) shows '0 matches' warnings on the booking views (documented as expected, but noisy). There's no way to scope a global to a route glob. Proposal: optional route: on a global component (or a per-app globals file) so multi-app corpora don't emit cross-app 0-match noise. Surfaced building the jetblue SelectFlights view.

#### 2026-09-02T03:10:45Z

SLAUGHTERED: reframed. 'Route-scoped globals' is a special case of multi-definition co-matching (additive views/components), tracked in [sightmap-3b57](/sightmap/yaks/3b/sightmap-3b57.md), which the user prefers as a more flexible model. See the jetblue two-app note added to 3b57.