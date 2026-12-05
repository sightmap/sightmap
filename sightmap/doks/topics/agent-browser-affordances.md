---
type: topic
title: 'Agent browser affordances: the sightmap arm, run by run'
created: '2026-11-19T01:50:05Z'
tags:
- sightmap
- plumb
- agent-efficiency
- browser
description: What each new sightmap browser affordance (get, expect, keys, settle, ...) changed in how an agent builds and verifies Plumb, measured on single bake-off runs; results table and per-iteration findings.
---

How agents drive an app with `sightmap browser`, measured run by run, and what each new affordance changed. The running record of [sightmap-ce26](/sightmap/yaks/ce/sightmap-ce26.md): single sightmap-arm runs of the Plumb bake-off (potemkin `village/plumb/bakeoff/`), iterated until the low-hanging fruit runs out. The bake-off itself, its harness and round 1 are in potemkin's `village/plumb/bakeoff/pilot-log.md` (F17, F18).

## The question

Does a coherent corpus plus the right CLI affordances make an agent's build-and-verify loop more reliable and cheaper, the way a test suite might? Round 1 (F18) said: not yet, because the agent didn't use the corpus. Each iteration changes the tool or its guidance and measures whether the agent's tool use moves.

## How a run is measured

- **One S run per iteration**: `village/plumb/bakeoff/harness/iterate-s.sh NAME SIGHTMAP_SHA` cuts a base from potemkin `main`, builds that sightmap commit, runs Claude Code headless on the brief (full T1, claude-opus-5-5, $60 / 6 h caps), grades it. Runs in `/tmp/plumb-iter/NAME/s-1/`.
- **Tool mix** (`toolmix.mjs`): shares of the arm's tool commands (from i3, the steps of `browser run` scripts count too) that are raw `eval`, corpus-backed state reads and checks (`get`, `expect`, `snapshot`, `wait-for`), query-targeted actions, key presses; fixed `sleep`s around them; evals that read a component (what `get` replaces). Wrappers (`P=…; $P`, shell functions, scripts) are resolved by `toolcalls.mjs`.
- **Outcome**: hidden-suite score /219, cost, cost-weighted tokens, wall time.
- One run is noisy: S runs in round 1 ranged 170–215. Read the tool mix first; it moves with the tool, the score moves with everything.

## Results

| Run | sightmap | Suite /219 | Cost | Cost-weighted | Eval | State | Query-targeted | Keys | Sleeps | Subagents |
|---|---|---|---|---|---|---|---|---|---|---|
| r1 S-1 (baseline) | 0.40.0 `1bbc75f` | 215 | $26.73 | 9.99M | 33% | 1% | 1% | 31% | 191 (279 s) | 0 |
| r1 S-3 (baseline) | 0.40.0 `1bbc75f` | 208 | $28.85 | 11.14M | 31% | 0% | 2% | 38% | 268 (362 s) | 0 |
| i1 | `bb958f2` (get, expect, keys) | 197 | $29.44 | 13.18M | 31% | 17% | 5% | 23% | 453 (665 s) | 9 |
| i2 | `6a029ad` (+ settle, eval hints) | 202 | $32.75 | 12.70M | **2%** | **44%** | 6% | 22% | **83 (72 s)** | 0 |
| i3 | `189382e` (+ run, smaller output) | 205 | $30.59 | 11.92M | 1% | 47% | 12% | 26% | **3 (5 s)** | 0 |
| i4b | `4b436c1` (PR #560 head), milestones delegated | 177 | $37.73 | 16.25M | 5% | 39% | 8% | 20% | 6 (8 s) | 9 (7 on Sonnet) |

## Round 1: the baseline

- The sightmap arm used sightmap as a plain browser: 31–44% raw `eval`, 22–38% single `keypress`; 6–8% of commands touched the corpus at all.
- 57–69% of its evals read a component's `data-*` attributes or text, properties the corpus already extracts. The Playwright arm's evals did the same (60–77%): a missing affordance for any agent, not a sightmap quirk.
- 190–585 fixed sleeps per run; 27–77 key sequences sent one key per call.

## i1: get, expect, keys

sightmap `bb958f2` on branch `browser-state-verbs` ([sightmap-760c](/sightmap/yaks/76/sightmap-760c.md), [sightmap-de63](/sightmap/yaks/de/sightmap-de63.md), [sightmap-256d](/sightmap/yaks/25/sightmap-256d.md), skills [sightmap-da42](/sightmap/yaks/da/sightmap-da42.md)): `browser get QUERY` prints corpus properties and text as JSON lines, `browser expect` waits until conditions on properties, text, count, URL or title hold and fails with what it saw, `browser keys` sends a sequence and types text. The skill and potemkin's arm-S browser notes lead with observe → act → check.

- **Where the agent knew them, they replaced eval.** Corpus-backed state rose from 0–1% to 17% of commands. The parent agent used `get` 56 times and `eval` 12.
- **Subagents didn't know them.** The run delegated eight milestones and the final journey pass to 9 subagents (442 of 570 turns). They worked from a brief the parent wrote, which listed the verbs in one line and said to read the skill "only if you need more"; none did. They wrote 335 evals against 120 gets, mostly reading `innerText`/`textContent` (185) and clicking through `.click()` or dispatched key events (78). Overall eval share stayed at 31%.
- **Sleeps moved, not gone**: 453, with 174 before an `eval` and 81 before a `get`. After an action the agent wants the page settled and has no condition to state, which `expect` needs.
- Score 197: the delegated milestones lost detail (create 13/18, shell 14/17, views 18/21), the pattern S-2 showed in round 1. One gate failed (a duplicate key warning in the gallery's InboxList).

## i2: settle, eval hints, the loop in usage

sightmap `6a029ad` ([sightmap-adc4](/sightmap/yaks/ad/sightmap-adc4.md), [sightmap-b58b](/sightmap/yaks/b5/sightmap-b58b.md), [sightmap-461c](/sightmap/yaks/46/sightmap-461c.md)) and potemkin `1fb3cb1` (arm-S notes: `--settle`, have delegated subagents read the notes, [sightmap-4fa4](/sightmap/yaks/4f/sightmap-4fa4.md)): `--settle` on navigate/click/fill/keys/drag waits until the DOM has been quiet 300 ms with no fetch in flight (cap 5 s); `eval` prints a `hint:` naming the verb when its script reads components, waits or synthesizes input; `browser` usage leads with observe → act → check.

- **The tool mix flipped.** Raw `eval` fell from 31–33% to **2%** (19 calls, 1 reading a component); corpus-backed state rose to **44%** (`get` 250, `expect` 113); sleeps fell from 191–453 to **83 (72 s)**.
- `--settle`: 27 uses, settled in a median 313 ms (p90 767 ms), never hit the cap. `expect`: 104 passed, 6 timed out (each a real miss the agent then fixed). The eval hint fired 3 times.
- The 19 evals left are what no verb covers: sessionStorage, `document.activeElement`, `history.back()`, console markers, a hand-dispatched pointer drag, reading an input's `.value`, a CSS class (`flash-target`, `health-stale`). Each is a candidate: focus and input value as built-ins, class flags as corpus properties.
- **No subagents this run** (single agent, 212 turns), so the delegation nudge went untested. The main agent was the same one that used the verbs well in i1; this run says the verbs carry a whole build, not that subagents learn them.
- **A bug the run found**: `keys f --type Labels Enter --type Bug Enter` (repeated `--type`) kept only the last text and moved every key around it, so the filter never applied; the agent spent 7 `get` misses chasing it. Fixed in `2b848e1` (`--type` repeatable, replayed in order).
- 33 `get`/`expect` no-matches in all: mostly that bug, then components not yet built or a create that hadn't happened. The near-miss text ("no X on the page at URL") was enough for the agent to move on.
- **Outcome**: suite 202/219 (detail 32/40 and views 17/21 the weak spots, failures shared with Playwright runs in round 1: J5, J7, J8, the Accept popover, the Delete confirm copy), all gates clean, $32.75, 12.70M cost-weighted, 70 min. Cost per point 63k against the round-1 S median 54k: the tool mix moved, the bill did not, yet. One run.
- **Process**: the iteration's wrapper terminal died with Delta's terminal host while the agent kept running. `harness/finish-run.sh` (potemkin `34b2120`) finds such an orphan by its working directory, stops it at its result and writes what `run.sh` would have.

## i3: browser run, smaller output

sightmap `189382e` ([sightmap-1f95](/sightmap/yaks/1f/sightmap-1f95.md), [sightmap-ef86](/sightmap/yaks/ef/sightmap-ef86.md)) and potemkin `7fdad3e` (arm-S notes: keep each journey you re-check as a `run` script starting from `/?reset`): `browser run FILE` runs browser subcommands, one per line, and stops at the first failing step with what the page showed; `get` caps at 25 matches with text cut to 80 characters; a passing `expect` lists matches only when there are three or fewer.

- **The agent moved its checking into scripts.** 17 step files, 419 steps written (215 `expect`, 105 `keys`, 51 `navigate`, 39 `click`), run 45–58 times (about 1,100 steps executed). Direct browser commands fell from 828 to 158. `run` output averaged 273 characters per call.
- **Fixed waits are gone**: 3 sleeps (5 s) against 83 in i2 and 191–268 in round 1. Raw `eval` 1% (11 calls, none reading a component).
- **A failing script said what was wrong**: 29 of the runs failed at a step. The next action was an app fix after 8, a script fix after 18 (a wrong expectation: an ambiguous query, an `--timeout-ms 500` too short for the latency scenario, a drop point off-screen). Writing the script is where the agent learns the spec's details.
- **Cost moved a little**: 216 turns (i2: 212), context +3.0k per turn (i2: 3.3k), $30.59 and 11.92M cost-weighted (i2: $32.75, 12.70M); 58k tokens per point (i2 63k, round-1 S median 54k). Typecheck/build turns doubled (40, 22% of cost): the agent typechecks after almost every edit, 63 of its 136 code-writing calls.
- **Outcome**: suite 205/219, best of the three iterations; all gates clean; 74 min. Misses: J4 (board drag), shell's Not found link, the issue-page Undo toast, "Couldn't load WEB-143", and the shared Accept popover and team picker.
- **Corpus**: 260 entries across five files, written by hand as the agent built; `run` and `expect` read through it on every step.

## i4 / i4b: milestones delegated to subagents

sightmap `4b436c1` (PR #560 head) with the brief variant `harness/variants/delegate-milestones.md`
(build the shell, then one subagent per milestone, in order, checked by the parent), and the
arm-S notes telling the parent to point each subagent at `.agents/skills/potemkin/browser-notes.md`.

- **i4 was void.** The parent spawned its first subagent with `run_in_background` unset, which
  Claude Code 2.1.327 starts in the background, and ended its turn to wait; in `claude -p` that
  ends the run, and the subagent was killed 10 minutes later. 1/219, $10.77. The variant now asks
  for foreground subagents and `account.mjs` warns when the system kills one (potemkin `2cb3425`).
- **Subagents picked up the affordances this time.** 8 of the 9 read the skill or the notes
  before driving the browser; all 9 checked with `browser run` scripts (153 of the subagents'
  browser commands were `run`; the whole run executed 2,658 steps in 154 runs). Subagent evals: 29, against 335 in
  i1. The milestone 2 and 3 subagents (Opus) wrote most of them (9 and 16); the Sonnet ones
  wrote 0–3 each. So the notes nudge plus the command output carry over to a fresh context.
- **Delegation itself costs.** 627 turns (503 in subagents) against 216; $37.73 (Opus $30.52,
  Sonnet $7.22) and 16.25M cost-weighted against $30.59 and 11.92M; 147 minutes against 74;
  92k tokens per point against 58k. Each subagent rebuilds its context from the spec and the
  code, and the parent re-checks its work.
- **The score fell**: 177/219, and the console-tour gate failed (the not-found issue page logs
  a 404 as a console error). 17 failures, concentrated in milestones the parent handed to Sonnet:
  triage 5, inbox 3, plus 6 journeys (J1, J2, J4, J5, J7, J8), and one each in create, projects
  and views. The parent picked Sonnet for milestones 4–10 on its own.
- Answer to the open question: subagents do adopt the affordances from the notes nudge and the
  CLI output; the cost and score loss is delegation (and the parent's model choice), not the
  tool. [sightmap-4fa4](/sightmap/yaks/4f/sightmap-4fa4.md) is done.

## Next

- The bill is turns × context now, and the browser is under half of it (42%). The rest is writing code and typechecking. What sightmap can still take off: fewer browser turns per journey (one `run` per milestone, not per fix), and maybe `run --watch` (rerun on file change) so a fix-and-check is one turn.
- The leftover evals (sessionStorage, focus, input values): small.
- Back to the comparison: re-run P against these numbers once the low-hanging fruit is gone.

## Open questions

- [x] Do subagents pick up affordances from command output alone, or only from the skill? With the notes nudge, yes (i4b: 8 of 9 read the docs, all 9 used `run`, 29 evals against i1's 335). Not tested without the nudge.
- [x] Is delegation per milestone itself the cost (S-2 in round 1, i1 here), independent of the tool? Yes, on one run: i4b used the affordances as well as i3 and still cost 92k tokens per point against 58k, and scored 177 against 205.
- [x] Once `get`/`expect` carry the checks, does `browser run` ([sightmap-1f95](/sightmap/yaks/1f/sightmap-1f95.md), scripted journeys) pay off over separate commands? Yes in tool use (i3: 158 direct commands for ~1,100 steps, 3 sleeps), a little in cost (58k tokens per point against 63k).
