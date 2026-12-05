---
id: sightmap-4fa4
title: 'Arm S browser notes: tell the agent to pass the notes to subagents it delegates browser work to'
status: shorn
type: task
priority: 2
created: '2026-11-19T01:49:25Z'
parent: sightmap-ce26
tags:
- plumb-r1
- guidance
---

Iteration 1: the parent's delegation brief listed the new verbs in one line and said to read the skill 'only if you need more'; the subagents didn't. One line in potemkin's village/plumb/bakeoff/base/arm-s/browser-notes.md: when delegating, have the subagent read this file first. A nudge, not a brief change.

#### 2026-11-19T01:50:22Z

*tracker-design · kind: move · from: hairy · to: shaving · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAFwLw5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-11-19T01:55:47Z

*tracker-design*

Built in sightmap 6a029ad (potemkin 1fb3cb1 for the notes); measured in iteration 2 ([sightmap-ce26](/sightmap/yaks/ce/sightmap-ce26.md)).

#### 2026-11-19T03:16:24Z

*tracker-design*

In the arm-S notes (potemkin 1fb3cb1). Untested: i2 spawned no subagents.

#### 2026-11-19T06:23:21Z

*tracker-design*

Testing in i4 (2026-11-19): sightmap 4b436c1 (= PR #560), brief + harness/variants/delegate-milestones.md ('build the shell yourself, then hand each later milestone to its own subagent'), so the run delegates on purpose. Question: do subagents use get/expect/run (via the notes nudge and the CLI's own output), or fall back to eval as in i1?

#### 2026-11-19T07:20:44Z

*tracker-design*

i4 (2026-11-19) void: the parent spawned its one subagent in the background (run_in_background unset; Claude Code 2.1.327 backgrounds by default, while i1 asked for foreground) and ended its turn to 'wait'. In -p mode that ends the run, and CC killed the subagent after 10 min (subagent_stats.killed.system=1). Suite 1/219, $10.77, nothing learned about tool adoption. Fixed in potemkin 2cb3425: the variant asks for foreground subagents, and account.mjs warns when the system killed a subagent. Rerunning as i4b.

#### 2026-11-19T09:57:45Z

*tracker-design*

i4b: resolved. 8 of 9 milestone subagents read the browser notes/skill, all 9 checked with browser run scripts, 29 evals (i1: 335). Delegation still costs: 177/219, $37.73, 92k tokens/point vs i3's 205, $30.59, 58k. Details: /sightmap/doks/topics/agent-browser-affordances.md

#### 2026-11-19T09:57:56Z

*tracker-design · kind: move · from: shaving · to: shorn · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAFwLw5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: shaving -> shorn
