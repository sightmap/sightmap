---
id: sightmap-a11e.6
title: CLI result-focusing flags are inconsistent across commands (audit + unify)
status: hairy
type: bug
priority: 3
created: '2026-08-15T18:45:00Z'
parent: sightmap-a11e
tags:
- toolset
- cli
---

Audit prompted by the SFDC run: `network get` rejects `--tab` even though
`network list`/`console list` accept it. Surveyed the whole command surface for
the flags a user needs to FOCUS results (`--tab`, `--limit`, `--url`/`--type`/
`--level`, `--sightmap-dir`). Two registration paths, and the ad-hoc one drifts:

- **Shared `addLiveFlags(fs, cmd)`** (cli.go) registers a uniform set —
  `addr`, `url`, `wait`, `tab`, `sightmap-dir` — AND routes through
  `parseFlagsAroundArgs` so flags work before or after positionals. Used by:
  capture, discover, gap, inspect, snapshot, suggest.
- **Ad-hoc devtools** (cmd_devtools.go), per subcommand:
  - `console list`: level, tab, limit, sightmap-dir
  - `console get`:  sightmap-dir ONLY
  - `network list`: type, url, tab, limit, sightmap-dir
  - `network get`:  request-file, response-file, sightmap-dir ONLY

## Defects / inconsistencies

1. **`get` drops `list`'s scoping flags, and the index space diverges.** The real
   footgun isn't just the missing `--tab`: `list` is `--tab`-filterable and prints
   an INDEX, but `get <index>` resolves against a GLOBAL index. So an index read
   off `list --tab X` does NOT address the same record via `get` when >1 tab is
   open. Principle to restore: **what `list` shows, `get` addresses — under the
   same filter.** Either accept `--tab` on `get` and index within that filtered
   view, or have `list` emit a stable id `get` consumes directly.
2. **`--limit` is not universal.** Present on console/network `list` (+ atlas,
   sel-check); absent on the other list-producing commands (discover, gap,
   suggest). If they can flood (Lightning `gap`/`discover` do), they should focus.
3. **devtools doesn't use the shared helper**, so `--tab`/`--sightmap-dir` are
   re-declared by hand per subcommand and drift. Fold the devtools commands onto
   a shared "focusing flags" helper (at least `--tab`/`--limit`/`--sightmap-dir`)
   so they're registered once.
4. **`sel-probe`/`sel-check` arg convention** (`-- 'selector'`, and selector must
   follow flags) is outside `parseFlagsAroundArgs`, unlike the rest of the live
   family — the a11e.4 doc bug is the surface symptom of this architectural
   outlier. Decide: bring them onto the shared parser, or keep the `--` convention
   and document it (a11e.4 does the doc half).

## Fix direction
Introduce a shared focusing-flags helper (or extend `addLiveFlags`) covering
`--tab` + `--limit` + `--sightmap-dir`, adopt it on the devtools `list`/`get`
subcommands, and make `get`'s index honor the same `--tab` filter as `list`.
Candidate to roll into the same near-term "toolset ergonomics" PR as a11e.1
(empty tree) + a11e.3/a11e.5 (stats). File a scrubbed individual upstream issue
when picked up (no a11e umbrella issue — the SFDC site-suite work stays private).

---
▸ 2026-08-16 Reparented 5e77.5 → a11e.6 (toolset bug belongs in the toolset herd,

not the skills herd).

---
▸ 2026-08-18T15:29:08Z

Consistency fix: parent field realigned to match the ID prefix (the intended herd per the reparent logs above). Tree is derived from the parent field, which had drifted from the ID.

---
▸ 2026-08-18 FILED upstream: https://github.com/sightmap/sightmap/issues/247
