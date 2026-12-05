---
id: sightmap-e100
title: Merge spec/docs/cli into unified sightmap/sightmap repo
status: shorn
type: chore
priority: 1
created: '2026-07-22T14:15:00Z'
tags:
- merge
---

Consolidate four repos into one public `github.com/sightmap/sightmap`:

- `spec` — formal spec (`spec/v1`, `seps`, `conformance`) + React marketing SPA (sightmap.org) + governance/design docs
- `docs` — Astro Starlight site (docs.sightmap.org)
- `cli` — Go library + `sightmap` CLI (de-facto reference impl), skills, npm wrapper, goreleaser
- `sightmap` — empty target

## Locked decisions
- Two sites kept separate for now (each own subdir + netlify.toml + base dir): docs (Astro) and web (React splash).
- Go: single module in `go/` → `github.com/sightmap/sightmap/go`; do NOT split cli/lib.
- npm stays `@sightmap/sightmap` (NOT @subtext). Binary stays `sightmap`.
- Single root `AGENTS.md`; drop `CLAUDE.md`.
- Fresh history: no faked graft. Drop all changelogs. Gitignore `.yaks/`, `.agents/`, `.claude/`.
- Keep legitimate Subtext stewardship/attribution refs; remove only stale-feature coupling (dies with sdk-design/changelog/authoring-mcp deletions).
- Divergence reconciliation deferred (see child .9).

## Commit stack
scaffold → spec → go impl → docs → web → CI. In-flight branches re-created after go import.
