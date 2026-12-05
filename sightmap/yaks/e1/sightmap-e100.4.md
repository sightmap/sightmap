---
id: sightmap-e100.4
title: Import Go implementation into go/
status: shorn
type: feature
priority: 1
created: '2026-07-22T14:15:00Z'
parent: sightmap-e100
depends_on:
- sightmap-e100.2
tags:
- merge
- go
---

Commit 3. Self-contained Go module under `go/`:

- module `github.com/sightmap/sightmap/go`; rewrite all internal imports
  `github.com/sightmap/cli/... -> .../sightmap/go/...`.
- cmd/ + library packages + go/conformance (NFA fixtures, distinct layer) + skills/ + go/docs/.
- npm wrapper stays `@sightmap/sightmap` (rename from @sightmap/cli); fix stale
  `@sightmap/sightmap` error string in bin; install.js download URL + goreleaser
  release.owner/name + release.yml retarget to sightmap/sightmap.
- Fixes latent go.mod-vs-remote mismatch (was module sightmap/cli, remote sightmap-cli).
- go-test CI added in .7.

---
shorn 2026-07-22 (commit 7dda6fb): Imported go/ single module (github.com/sightmap/sightmap/go):
cmd + all lib pkgs + conformance + skills + docs + testdata + goreleaser + npm wrapper.
Rewrote module path across go.mod + 66 .go files; `go build` + `go test ./...` PASS, gofmt clean.
Retargeted npm @sightmap/cli->@sightmap/sightmap, install.js/goreleaser/README/skills URLs to
sightmap/sightmap, go install path -> .../sightmap/go/cmd/sightmap. Dropped redundant npm/.gitignore.
Release workflow deferred to .7 (CI). Fixed latent go.mod/remote mismatch.
