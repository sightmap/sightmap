---
id: sightmap-ce26
title: 'Make the sightmap arm suck less: iterate S-only runs on new browser affordances'
status: shorn
type: task
priority: 1
created: '2026-11-19T01:49:18Z'
tags:
- plumb-r1
- browser
- agent-efficiency
---

Joel, 2026-11-18: after Plumb round 1 (potemkin pilot-log F18, a wash between arms), iterate single S-arm runs with new sightmap affordances until the low-hanging fruit runs out, then compare with Playwright again. Each iteration: a sightmap commit on branch browser-state-verbs, one S run via potemkin's village/plumb/bakeoff/harness/iterate-s.sh, measured with toolmix.mjs (eval / state / query / keys shares, sleeps) plus suite and cost. Running record: /sightmap/doks/topics/agent-browser-affordances.md. Children: one per affordance or guidance change.

#### 2026-11-19T01:49:26Z

*tracker-design · kind: move · from: hairy · to: shaving · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAFwLw5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-11-19T01:50:06Z

*tracker-design*

Iteration 1 done: findings and plan in /sightmap/doks/topics/agent-browser-affordances.md#i1-get-expect-keys. i2 children: [sightmap-adc4](/sightmap/yaks/ad/sightmap-adc4.md) (settle), [sightmap-b58b](/sightmap/yaks/b5/sightmap-b58b.md) (self-teaching output), [sightmap-461c](/sightmap/yaks/46/sightmap-461c.md) (get text), [sightmap-4fa4](/sightmap/yaks/4f/sightmap-4fa4.md) (notes nudge).

#### 2026-11-19T01:55:44Z

*tracker-design*

Iteration 2 running (2026-11-19): sightmap 6a029ad (adds --settle on actions, eval hints, the loop in usage), potemkin main@1fb3cb1 (arm-S notes: --settle, have delegated subagents read the notes). Run /tmp/plumb-iter/i2/s-1, log /tmp/plumb-i2.log.

#### 2026-11-19T03:16:25Z

*tracker-design*

Iteration 2 done: eval 2%, state 44%, sleeps 83; suite 202, $32.75. Findings and next in /sightmap/doks/topics/agent-browser-affordances.md#i2-settle-eval-hints-the-loop-in-usage. keys --type repeat bug found and fixed (2b848e1).

#### 2026-11-19T04:29:49Z

*tracker-design*

Iteration 3 running: sightmap 189382e (browser run, smaller get/expect output), potemkin 7fdad3e (notes: journeys as run scripts). Run /tmp/plumb-iter/i3/s-1, log /tmp/plumb-i3.log.

#### 2026-11-19T05:51:24Z

*tracker-design*

Iteration 3 done: suite 205 (best so far), $30.59, 11.92M, 58k/pt; direct commands 158 with ~1,100 run steps; sleeps 3. Browser is now 42% of cost; code writing + typecheck the rest. Findings: /sightmap/doks/topics/agent-browser-affordances.md#i3-browser-run-smaller-output

#### 2026-11-19T06:21:05Z

*tracker-design*

Landing: sightmap PR #560 (https://github.com/sightmap/sightmap/pull/560) carries get, expect, keys, run, --settle, eval hints and the skill (branch browser-state-verbs, 4b436c1, changeset minor). CI green; main needs an approving review. Gut check vs round-1 P: i3 205/219 at 58k tokens/pt vs P median 207 at 55k — level on score and cost; S now verifies through the corpus (1% eval vs P's 31-41%, 3 sleeps vs P's 1-277).

#### 2026-11-19T09:57:46Z

*tracker-design*

i4b (delegated milestones): 177/219, $37.73, 92k tok/pt. Subagents adopt get/expect/run via the notes nudge; delegation is the cost. 4fa4 shorn.

#### 2026-11-24T17:53:11Z

*Joel Webber · kind: move · from: shaving · to: shorn*

moved: shaving -> shorn

#### 2026-11-24T17:53:11Z

*Joel Webber · kind: change*

All children done.
