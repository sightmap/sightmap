---
id: sightmap-fb95
title: 'Tooling: surface visible-vs-total match counts for responsive duplicates'
status: hairy
type: feature
priority: 3
created: '2026-09-02T04:57:42Z'
parent: sightmap-5a89
tags:
- authoring
- toolset
---

Responsive layouts keep hidden mobile/desktop duplicates in the DOM (Tailwind md:hidden), so many jetblue components (cb-price-summary, the checkout Continue button, date inputs) match 2 offline with only 1 visible. sel-probe reports 'N matches' with no visibility split, so an author can't tell a genuine 2-instance component from a responsive dupe, and the rule-2 per-instance-property requirement fires on dupes that are really one logical control. Also drove the sightkick e1ce bug (action clicked the hidden copy). Proposal: sel-probe / snapshot report 'N matches (M visible)' using the same IsVisible signal coverage already computes, and consider relaxing/annotating the multi-match property warning when the extra matches are all hidden. Sits alongside the offline model's lack of a per-node visibility field for authoring queries.
