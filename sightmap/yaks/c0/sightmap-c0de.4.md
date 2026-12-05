---
id: sightmap-c0de.4
title: Review + summarize the stack atop PR 225 (234 -> 236 -> 237 -> 238)
status: shorn
type: chore
priority: 3
created: '2026-08-17T14:00:00Z'
tags:
- browser
- review
---

Clint stacked 4 PRs on 225 (`fix/selectors-through-shadow`):
- 234 `clint/deepquery-shadow-order` — fix shadow-DOM match order + extract deepquery.js
- 236 `clint/embed-browser-js` — extract embedded eval scripts to real .js + Jest
- 237 `clint/compose-embedded-js` — compose each script's DeepQueryJS dep once
- 238 `clint/prettier-format-js` — add prettier, format extracted JS

225 took a FORCED UPDATE on fetch — verify the stack still sits cleanly on it
(gh stack view / ancestry check). Summarize each PR's change and flag issues.
Review-only unless the user asks to land.

## Findings (2026-08-17)
Structure: invariant holds — each branch contains its parent's tip
(main->225->234->236->237->238). Clint cascaded correctly after 225's forced
update; no re-alignment needed. All 5 currently MERGEABLE.

Validation at top of stack (238):
- go build ./... OK; go test browser/authoring/observe/cmd all PASS.
- npm test (jest): 6 suites / 55 tests PASS.
- npm run fmt:check (prettier): clean.

Per-PR:
- 225 (Joel, base): deepquery.go shadow-piercing helper + all call sites
  (scan/actions/bounds/sel_probe/properties) + spec + changeset. Foundation.
- 234: real fix — old __smDeepQueryAll returned shadow matches AFTER light ones
  regardless of doc position (disagreed with probe.js procNode order); rewritten
  as one recursive children pass interleaving shadow at the procNode point.
  Extracted to deepquery.js via go:embed. Adds jest+jsdom + the big
  package-lock (jest toolchain). Fix looks correct + well tested.
- 236: extract all remaining inline eval strings (scan/actions/bounds/sel_probe/
  properties) to real .js via go:embed + .test.js. Good testability win.
- 237: compose each script's DeepQueryJS dep once instead of duplicating.
- 238: add prettier + .prettierignore, reformat the extracted JS. Tooling only.

ISSUES / FLAGS:
1. CI GAP (main one): no workflow runs `npm test`/jest or `prettier --check`.
   go.yml is Go-only; spec.yml runs `npm ci` for spec tooling but not the JS
   suite. The 55 new jest tests + fmt:check won't gate PRs. Recommend a js.yml
   (npm ci + npm test + npm run fmt:check), path-filtered on go/**/*.js,
   package.json, jest.config.js, .prettierignore.
2. Minor: jest-haste-map collision warning from gitignored npm-staging/ (local
   artifact). Could add modulePathIgnorePatterns to jest.config.js to silence.
3. Changeset: 225 carries one; the 234/236/237/238 changes are internal
   (extraction/tooling, no consumer-facing behavior change beyond 225's fix) so
   skipping is defensible — but confirm 234's order fix is captured (225's
   changeset predates it; the fix rides 234).
