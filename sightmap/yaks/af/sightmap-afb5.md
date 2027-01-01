---
id: sightmap-afb5
title: 'Narrow the browser surface to primitives: retire run, shrink expect to one wait, record navigations'
status: shaving
type: task
priority: 2
created: '2026-12-22T21:52:10Z'
tags:
- browser
- cli
---

sightmap's browser CLI and sightkick's signals both grew a way to script a journey and judge it. Proposal: sightmap keeps live primitives over one session (act, read, shape, record, and one wait), and sightkick owns everything that relates two moments (sequences, timing between events, carried values, judgements). Full write-up: the sightkick farm's dok `sightkick/doks/sightmap-boundary.md`.

## What changes here

1. **Retire `browser run`.** Deprecate for a release with a warning that points at `sightkick signals check`, then remove; `get --as` goes with it. sightkick never calls `run`. The `sightmap-browser` skill stops teaching it (it ships downstream).
2. **Shrink `expect` to one wait** ("until QUERY holds / is gone / has N matches, optionally for D, within T"), predicates in the query (compquery has comparisons since #630). Keep `--gone`, `--count`, `--for`, `--not-before`, `--timeout-ms`, `--url` and the want/saw message. Drop `--request`/`--body-has`/`--since`, `--console`, `--storage`, `--clipboard`, `--title`, `--query`, `--session`, the list flags and `--text`. Fold `wait-for` into it. sightkick's backend uses only the kept slice.
3. **Record navigations in the daemon**, as a log beside network and console (URL plus pushed / replaced / traversed / reloaded / loaded, `--since`), so sightkick can drop its injected history watcher (closes three sightkick yaks).

## Open yaks that follow the decision

- obviated if 1 and 2 land: [sightmap-d402](/sightmap/yaks/d4/sightmap-d402.md) (`get --as` one field), [sightmap-2298](/sightmap/yaks/22/sightmap-2298.md) (`expect --not-before` origin, sightkick times it), [sightmap-33b3](/sightmap/yaks/33/sightmap-33b3.md) (navigate/expect by view: sightkick's `at:` already builds view URLs), [sightmap-0894](/sightmap/yaks/08/sightmap-0894.md) (`wait-for` message)
- fix either way: [sightmap-f7ab](/sightmap/yaks/f7/sightmap-f7ab.md) (`run`'s help promises relative-path resolution nothing implements)
- consistent with it: [sightmap-dbdb](/sightmap/yaks/db/sightmap-dbdb.md) becomes "device gets `get` and the same wait"
- unaffected primitives: [sightmap-97d1](/sightmap/yaks/97/sightmap-97d1.md), [sightmap-4d89](/sightmap/yaks/4d/sightmap-4d89.md), [sightmap-020b](/sightmap/yaks/02/sightmap-020b.md), [sightmap-92b7](/sightmap/yaks/92/sightmap-92b7.md), [sightmap-fcfc](/sightmap/yaks/fc/sightmap-fcfc.md), [sightmap-6832](/sightmap/yaks/68/sightmap-6832.md)

#### 2026-12-22T21:53:27Z

*yak-tidy-2212 · kind: ask · needs: human*

asked: needs human

Three decisions, each with my lean:

1. **Retire `browser run`?** Deprecate for one release with a warning pointing at `sightkick signals check`, then remove (and `get --as`). Lean: yes. sightkick never calls it, and the retired evaluation harness was its only user. The cost is downstream: the `sightmap-browser` skill teaches it, and it ships to other tools.
2. **Shrink `expect` to one wait and fold `wait-for` into it?** Keep a query plus `--gone`, `--count`, `--for`, `--not-before`, `--timeout-ms`, `--url`; drop the request, console, storage, clipboard, title, query, session, text and list flags. Lean: yes. Alternative: leave `expect` as an ad-hoc convenience for agents and only stop growing it. That is cheaper now, but the two predicate languages keep drifting.
3. **Record navigations in the daemon** (a log beside network and console) so sightkick can drop its injected history watcher? Lean: yes. It closes sightkick-fc49, -c2b6 and -5e7a.

#### 2026-12-22T22:03:03Z

*Joel Webber · kind: answer · needs: agent*

1. SGTM. It was only ever in the public repo fairly briefly, and I'm pretty sure no one's used it. We should pull it from the skill as well.
2. Agreed -- `expect` still seems useful, as we wouldn't want to force polling. We should just ensure that there's a single predicate syntax, preferably with any parser/implementation in one place, and shared as necessary.
3. Yup, that definitely seems like it pays its freight.

#### 2027-01-01T19:52:41Z

*Joel Webber · kind: move · from: hairy · to: shaving*

moved: hairy -> shaving

#### 2027-01-01T19:52:41Z

*Joel Webber · kind: pickup*

picked up

#### 2027-01-01T20:06:14Z

*pi:e96c9750*

Status, 2027-01-01 (after the decisions of 2026-12-22, all three yes): **decided, nothing built yet.** The three changes are not on `main` or in 0.44.0.

What the code does now:

- `browser run` has no deprecation warning, and `get --as` is intact.
- `browser expect` still takes every flag the yak drops (`--request`, `--console`, `--storage`, `--clipboard`, `--text`, the list flags, ...), and `wait-for` is a separate command.
- The daemon keeps no navigation log; sightkick still registers its own history watcher with `inject --persist` and drains it with `eval`.
- The six yaks that follow the decision (d402, 2298, 33b3, 0894, f7ab, dbdb) are all hairy.

Who would feel each change:

- **`browser run`**: no caller left. potemkin's last users went with the Plumb retirement (potemkin#28), sightkick never calls it, and a search of sites, surveyor, verify, wizard, cli, cookbook, mktg and subtext finds none. What remains is teaching: `go/skills/sightmap-browser/SKILL.md` and its copy in `skills/`, `docs/cli/interaction.mdx`, and the changelog entries.
- **`expect`**: sightkick's CLI backend uses `--prop`, `--gone`, `--url`, `--for`, `--timeout-ms` and `--not-before`, and `sightkick call --via cli` uses `wait-for --view` and `--component`. Shrinking `expect` means sightkick folds `--prop` into the query first, and `wait-for` needs a home (`--view` and `--load` only if something still uses them).
- **navigation log**: sightkick reads its own watcher in `internal/signals/backend.go`; once the daemon logs navigations, that script goes and sightkick-fc49, -c2b6 and -5e7a close.

Suggested order, each its own release:

1. **Stop teaching `run`** and add the deprecation warning (the skill and docs first, since the skill ships downstream). Small, nothing depends on it.
2. **Navigation log** in the daemon with `--since`, then sightkick's change to read it. It closes three sightkick yaks and removes the most code.
3. **Narrow `expect`** to the one wait, with one predicate parser shared with compquery (Joel's condition on 2026-12-22), folding `wait-for` in. It needs sightkick's `--prop` change first, so it goes last.
4. **Remove `run`** and `get --as` one release after 1.

#### 2027-01-01T21:14:14Z

*poppy-design*

Progress, 2027-01-01, on Joel's go-ahead to remove aggressively (no deprecation period):

- **Part 1**, `browser run` and `get --as` gone: [#641](https://github.com/sightmap/sightmap/pull/641) ([sightmap-8a9f](/sightmap/yaks/8a/sightmap-8a9f.md)).
- **Part 2**, `expect` one wait over one predicate language, `wait-for` gone: [#642](https://github.com/sightmap/sightmap/pull/642), stacked on #641 ([sightmap-d11f](/sightmap/yaks/d1/sightmap-d11f.md)). The predicates a component must satisfy are written in the query and read by one implementation shared with `get`, `click` and the rest; `[k=""]` now holds for an absent property.
- **Part 3**, the daemon's navigation log: [#643](https://github.com/sightmap/sightmap/pull/643) ([sightmap-dce2](/sightmap/yaks/dc/sightmap-dce2.md)).
- **Consumers**: sightkick follows `expect` in [sightkick#87](https://github.com/sightmap/sightkick/pull/87) and reads the log in [#88](https://github.com/sightmap/sightkick/pull/88) (draft, needs the release); potemkin's scripts and skills move in [potemkin#29](https://github.com/fullstorydev/potemkin/pull/29), which works on today's sightmap.
- Verified together: a sightmap built from #642 + #643 and a sightkick from #87 + #88 pass Tack's whole judge through potemkin's script.

When the PRs merge and 0.45.0 ships, the follow-ups that this obviates can go: [sightmap-d402](/sightmap/yaks/d4/sightmap-d402.md) (`get --as` one field), [sightmap-2298](/sightmap/yaks/22/sightmap-2298.md), [sightmap-33b3](/sightmap/yaks/33/sightmap-33b3.md), [sightmap-0894](/sightmap/yaks/08/sightmap-0894.md). [sightmap-f7ab](/sightmap/yaks/f7/sightmap-f7ab.md) goes with `run`'s help; [sightmap-dbdb](/sightmap/yaks/db/sightmap-dbdb.md) (device gets `get` and the same wait) is the one left that is not started.
