---
id: sightmap-720d
title: 'Authoring skill: reframe property guidance around PURPOSE (discriminator + signal), stop rewarding label/text noise'
status: shorn
type: task
priority: 2
created: '2026-09-07T01:53:27Z'
tags:
- authoring
- skills
- properties
---

Feeds sites-be35 (sites herd; tool-first authoring epic). Concrete sightmap-authoring skill change.

Problem: our own guidance nudges toward noise. 'Property extraction principles' mandatory rule 1 -- 'every child component that is a link or button MUST have at least one property' -- is satisfied by label: text busywork (e.g. FeedbackButton label='Give Feedback'), because it demands A property, not a USEFUL one. Meanwhile extract mode 'text' defaults to the accessible name, which the snapshot already prints, and snapshot Rule A suppresses a property whose value equals the name -- so a lone label/text property is provably redundant.

Fix direction:
- Reframe properties around the two purposes a property can serve: (a) DISCRIMINATOR that makes an otherwise-ambiguous instance addressable (ProductCard[sku=..], FormField discriminated by a STABLE hook), (b) SIGNAL/snapshot context that a downstream event/agent needs (name, sku, price, rating, status). If a property serves neither, do not add it.
- Rewrite rule 1: a link/button (and any driven node) must carry a USEFUL property -- a discriminator or a signal datum -- explicitly NOT 'text' that merely restates the accessible name (already shown/suppressed).
- Audit the rest of the skill for other busywork nudges; keep rule 2 (per-instance discriminator, [sightmap-d5b0](/sightmap/yaks/d5/sightmap-d5b0.md)) but re-anchor it to usefulness/addressability rather than mere presence.
- Consider a coverage/lint counterpart (revives [sightmap-d5b0](/sightmap/yaks/d5/sightmap-d5b0.md) Thread 2): flag a property whose resolved value equals the accessible name, or a component padded with only a lone text/label property -- the 'add a real discriminator / drop the noise' nudge, analogue of the conflict/0-match warnings.

Note d5b0's rule already exists and works for the discriminator case; this widens the lens to signal-context AND anti-noise. Grounded in jetblue (sites-be35 child on property discipline).

#### 2026-09-07T01:54:36Z

Owning thread: sites-a67b (property discipline) under epic sites-be35 (sites herd). Prose cross-repo link; no formal facility.

#### 2026-09-07T23:39:16Z

*Joel Webber*

PR open: sightmap/sightmap#403 (skill/property-purpose-guidance). Includes finding A (responsive-duplicate carve-out on rule 2). Validated on JB (21 noise props dropped, 0 tool breakage). -> shorn on merge.

#### 2026-09-08T16:13:14Z

*Joel Webber*

Resolved by #403 (property-purpose authoring guidance), merged to main. Shearing per the on-merge follow-up.