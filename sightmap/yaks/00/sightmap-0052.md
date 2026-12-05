---
id: sightmap-0052
title: Live (sel-probe) vs offline (Go tree) matcher divergence — 'verified' selectors
status: shorn
type: bug
priority: 2
created: '2026-07-26T15:36:36Z'
tags:
- match
- selectors
- loudness
source: https://github.com/sightmap/sightmap/issues/41
---

sel-probe matches against the LIVE DOM but snapshot/coverage/capture use the offline Go tree matcher, and they disagree — so the skill's mandated 'sel-probe before writing YAML' discipline creates false confidence. Verified divergences (Plane eval D6): (1) [id^="..."] matched 6 live / 0 offline — id is a dedicated node field, not an attribute, so attribute-selectors on id don't match offline (an undocumented twin of the known [class*=] rule); (2) 'placeholder' and most non-class attributes aren't captured for form elements in the offline tree, so selectors on them match live but not offline; (3) svg class extraction is broken (SVGAnimatedString), so [class] on SVG and :has(svg.lucide-x) fail offline. Fix: bring the offline node model to parity — capture id as a matchable attribute (or teach the matcher), capture placeholder/common form attrs, and fix svg className extraction; OR, at minimum, have sel-probe warn when a selector can't be represented offline. Origin: Plane eval D6.
