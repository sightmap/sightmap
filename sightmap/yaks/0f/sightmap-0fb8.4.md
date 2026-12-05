---
id: sightmap-0fb8.4
title: '''Observe-side runtime conflict warnings: equal-specificity view ties + one'
status: shorn
type: bug
priority: 2
created: '2026-07-27T15:46:37Z'
parent: sightmap-0fb8
tags:
- loudness
- observe
- snapshot
- corpus
---

Runtime complement to the STATIC corpus-conflict warnings (fd94/#65, shipped in #71). Static checks run in validate (corpus-only); these need the live page. Two triggers, surfaced in snapshot/observe output: (1) COMPONENT multi-match — one DOM node directly matched (T1) by >=2 DISTINCT component names (ApplySightmap is first-match-wins per node, silently; same name across many nodes is normal, not a conflict). This is a CLEAR silent-failure win, independent of the decomposition SEP. (2) VIEW equal-specificity tie — >=2 view routes match the URL at the same top specificity score (order decides silently). This part is PROVISIONAL: per f9b9 Q3 refinement the specificity/route-override model is unratified and the decomposition SEP (3b57) may reshape or reclassify it — implement the warning but keep it flagged as provisional and make sure opt-in decomposition (if 3b57 lands) can suppress it. Reuse the validate severity model (Severity+Code) from #71 for the observe surface where practical (codes e.g. 'component-multi-match', 'view-ambiguous'). Offline-testable on burrito with crafted overlapping corpora. Public issue: hold until semantics firm up (the view-tie half is provisional) — promote then.
