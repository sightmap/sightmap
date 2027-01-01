---
id: sightmap-8a9f
title: Remove browser run and get --as; the skill and docs stop teaching them
status: shaving
type: task
priority: 2
created: '2027-01-01T20:34:22Z'
parent: sightmap-afb5
tags:
- browser
- cli
---

Part 1 of [sightmap-afb5](/sightmap/yaks/af/sightmap-afb5.md), no deprecation period (Joel, 2027-01-01: nobody uses it). Delete `browser run`, `get --as` and the `$VAR` expansion, the `--since step|run` modes that only exist for run scripts, the run-step tests, the `sightmap-browser` skill's section (both copies), `docs/cli/interaction.mdx`'s section, and any other mention that teaches them. Changelog entries stay (they are history).

#### 2027-01-01T20:35:05Z

*poppy-design · kind: move · from: hairy · to: shaving*

moved: hairy -> shaving

#### 2027-01-01T20:57:58Z

*poppy-design*

PR [#641](https://github.com/sightmap/sightmap/pull/641): `browser run`, `get --as`, `storage get --as` and the run-only `--since` windows removed; skill and docs rewritten; e2e tests call commands one at a time. `go test ./...` and the Chrome-backed suites pass. Shearing when it merges.
