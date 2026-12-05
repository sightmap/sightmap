---
id: sightmap-0fb8
title: 'Loudness arc: turn silent degradations into loud, actionable failures (v0)'
status: shorn
type: task
priority: 1
created: '2026-07-26T16:16:59Z'
tags:
- loudness
source: https://github.com/sightmap/sightmap/issues/89
---

Both the Top Five and Plane evals reached the SAME top-line conclusion: Sightmap's dominant failure mode is SILENT — wrong/absent input degrades to '0 matches ✓', dropped fields, an empty snapshot, or a hang, instead of an error the user (or agent) can act on. This umbrella tracks the arc of converting each silent trap into a loud/correct signal, which is also the prerequisite set the macros/test-substrate work needs before it can be trusted. Members (labeled 'loudness'):\n- [sightmap-5879](/sightmap/yaks/58/sightmap-5879.md)  routes ignore trailing slashes -> views silently never match (P1)\n- [sightmap-a6c1](/sightmap/yaks/a6/sightmap-a6c1.md)  circular $ref hangs every corpus-loading command (P1)\n- [sightmap-f9b9](/sightmap/yaks/f9/sightmap-f9b9.md)  validate silently accepts unknown keys / missing name+selector / unresolved $ref / dup views+components (strict + spec review)\n- [sightmap-e1b4](/sightmap/yaks/e1/sightmap-e1b4.md)  coverage counts invisible nodes and green-lights unrendered pages ('0 interactive ✓')\n- [sightmap-7375](/sightmap/yaks/73/sightmap-7375.md)  snapshot exits 0 on a corpus parse error\n- [sightmap-0052](/sightmap/yaks/00/sightmap-0052.md)  sel-probe (live) vs offline matcher divergence -> 'verified' selectors silently dead\n- [sightmap-2b73](/sightmap/yaks/2b/sightmap-2b73.md)  interactions silently no-op (off-screen click/fill, React fill, SPA anchor click) + missing success feedback\n- [sightmap-753d](/sightmap/yaks/75/sightmap-753d.md)  ViewForURL first-match instead of most-specific -> silently wrong view\nNot in the arc but adjacent: 074a/87ff (silently-dropped source:/requests: — a cheap stopgap is to WARN on present-but-ignored fields; full fix is implementation). Sequence this arc first for v0.

#### 2026-07-31T21:46:48Z

Fold-in from evals: (a) a stale/0-match component is silent in the default 'snapshot' path — only 'snapshot --coverage' warns; make the default read path surface it. (b) 'scroll' silently no-ops on virtualized lists while reporting success (see 2b73). Both are loudness-arc items covered by #89.