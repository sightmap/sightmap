---
id: sightmap-e100.7
title: Unified CI workflows
status: shorn
type: chore
priority: 1
created: '2026-07-22T14:15:00Z'
parent: sightmap-e100
depends_on:
- sightmap-e100.3
- sightmap-e100.4
- sightmap-e100.5
tags:
- merge
- ci
---

Commit 6. Replace three repos' CI with path-filtered jobs:
- go-test (NEW — cli had only release.yml)
- spec-validate (schema/examples/conformance via ajv)
- docs-build + lychee link-check (fix stale `pnpx @sightmap/sightmap validate`)
- release (goreleaser + npm) retargeted to sightmap/sightmap, working-directory: go

---
shorn 2026-07-22 (commit 56a04eb): Added path-filtered workflows go.yml/spec.yml/docs.yml/
web.yml + release.yml + .github/lychee.toml. go-test is NEW (cli had only release). Committed
spec/package-lock.json for reproducible `npm ci`. Retargeted release to sightmap/sightmap
(goreleaser workdir go, npm publish go/npm). All YAML parses; go test / spec validate / docs
build / web build each verified locally green. Updated AGENTS.md with a CI section. Netlify
base-dir is a dashboard setting (noted in maintainers/releasing.md).
