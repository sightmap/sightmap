---
id: sightmap-d11f
title: Narrow expect to one wait (predicates in the query), fold wait-for into it
status: shaving
type: task
priority: 2
created: '2027-01-01T20:34:22Z'
parent: sightmap-afb5
tags:
- browser
- cli
---

Part 2 of [sightmap-afb5](/sightmap/yaks/af/sightmap-afb5.md). `expect` becomes: until QUERY holds, or is gone, or has N matches, optionally for D ms, within T ms, optionally with a page-path check; fail with want/saw. Predicates are written in the query and parsed and evaluated in one place (compquery), so `--prop` goes, and with it `--text`, `--no-text`, the list flags, `--request`/`--body-has`/`--since`, `--console*`, `--storage*`, `--session`, `--clipboard`, `--title`, `--query`. `wait-for` folds into `expect`. Joel, 2026-12-22: one predicate syntax, one implementation. Needs the query to reach what `--prop` reads today (visible, box, computed style, ancestor properties, the value, absent/present); sightkick folds its props into the query in [the sightkick side](/sightmap/yaks/af/sightmap-afb5.md).

#### 2027-01-01T20:40:52Z

*poppy-design · kind: move · from: hairy · to: shaving*

moved: hairy -> shaving

#### 2027-01-01T20:57:58Z

*poppy-design*

PR [#642](https://github.com/sightmap/sightmap/pull/642), stacked on #641.

- `expect` keeps the query, `--count`, `--gone`, `--url`, `--for`, `--not-before`, `--timeout-ms`. Predicates name the corpus's properties, else `text`, `visible`, `focused`, `value` and the box, read by one implementation shared with `get`, `click`, `fill` and the rest.
- compquery: an absent property reads as empty, so `[k=""]` is the exact negation of `[k!=""]`.
- Removed with about 850 lines of condition code: `--prop`, `--text`, `--no-text`, `--focused`, `--title`, `--query`, the list checks, and `--request`, `--console`, `--storage`, `--clipboard`; and `wait-for`. Each has its own read (`network list`, `console`, `storage get`, `get clipboard`, `get page`, `get --props style:…`). Computed-style comparison went with them: sightkick has its own.
- Not done, on purpose: `bounds` still matches a query on the corpus's properties alone, and the library keeps `browser.WaitForURL` and `WaitForSelector` (a Chrome test uses one).
- Live check on Tack: `expect 'IssueRow[visible=true]' --count '>=3'`, box predicates, and a failure that says what the page has instead.
