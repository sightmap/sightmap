---
id: sightmap-ef86
title: 'browser get/expect: keep output small on long lists'
status: shorn
type: feature
priority: 1
created: '2026-11-19T04:23:08Z'
parent: sightmap-ce26
tags:
- plumb-r1
- browser
---

Iteration 2 (/sightmap/doks/topics/agent-browser-affordances.md#i2-settle-eval-hints-the-loop-in-usage): with eval gone, cost is turns × context (212 turns, +3.3k/turn). get without --props prints every match with its full text (76 IssueRows ≈ 76 long lines), and a passing expect prints every match too (expect IssueRow --count '>=1' dumps the list). Truncate text in default output, cap a bare get at 25 matches with a note, and have expect print matches only when there are a few.

#### 2026-11-19T04:23:09Z

*tracker-design · kind: move · from: hairy · to: shaving · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAFwLw5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-11-19T04:29:47Z

*tracker-design*

Built in sightmap 189382e: get caps at 25 matches (--limit) with text cut to 80 chars; a passing expect prints matches only when there are ≤3. Measuring in i3.

#### 2026-11-19T05:51:22Z

*tracker-design*

Measured in i3: run output averaged 273 chars; get used 13 times directly. Context growth 3.3k→3.0k per turn.

#### 2026-11-19T05:51:23Z

*tracker-design · kind: move · from: shaving · to: shorn · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAFwLw5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: shaving -> shorn
