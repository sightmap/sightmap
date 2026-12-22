---
id: sightmap-c1a0
title: Wire the browser-JS Jest suite + prettier check into CI
status: shorn
type: chore
priority: 3
created: '2026-08-17T16:00:00Z'
tags:
- ci
- browser
---

The 225 stack (234/236/237/238) introduced a Jest+jsdom suite and a prettier
`fmt:check`, but nothing in CI runs them:
- go.yml is Go-only.
- spec.yml runs `npm ci` for spec tooling but never `npm test` or prettier.
So the 55 new jest tests + fmt:check don't gate any PR.

Proposed: add a path-filtered `.github/workflows/js.yml` that runs
`npm ci` -> `npm test` (jest) -> `npm run fmt:check`, triggered on changes to
`go/**/*.js`, `package.json`, `package-lock.json`, `jest.config.js`,
`.prettierignore`. Node 22 (match spec.yml).

Minor follow-ons:
- jest-haste-map collision warning from gitignored `npm-staging/`: add it to
  `modulePathIgnorePatterns` in jest.config.js.

Context: surfaced while reviewing the 225 stack. Not blocking those PRs, but
the tests are currently unenforced.

#### 2026-12-22T21:50:33Z

*yak-tidy-2212*

Already fixed upstream: the go.yml js job runs `npm run fmt:check` and `npm test`. Found in a triage of open browser yaks against v0.43.0 (code inspection).

#### 2026-12-22T21:50:33Z

*yak-tidy-2212 · kind: move · from: hairy · to: shaving · thread: ksQQra4Mqt-1RaqlOPxk4d5HZJLOAMg8P5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-12-22T21:50:34Z

*yak-tidy-2212 · kind: move · from: shaving · to: shorn · thread: ksQQra4Mqt-1RaqlOPxk4d5HZJLOAMg8P5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: shaving -> shorn

#### 2026-12-22T21:50:34Z

*yak-tidy-2212 · kind: change · section: none*

No user-facing change.
