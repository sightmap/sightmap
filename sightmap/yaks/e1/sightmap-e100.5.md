---
id: sightmap-e100.5
title: Import docs site
status: shorn
type: feature
priority: 1
created: '2026-07-22T14:15:00Z'
parent: sightmap-e100
depends_on:
- sightmap-e100.2
tags:
- merge
- docs
---

Commit 4. Astro Starlight site under `docs/`:

- Preserve netlify.toml, OG-image gen, fonts, redirects, lychee link-check.
- Single-source the Spec section from `spec/v1/*` (render/import canonical md); delete the
  verbatim `reference/schema.mdx` copy; thin `spec/*.mdx` to narrative-only.
- Rebuild Authoring section from `go/docs` reference + skills (Go CLI ground truth). DELETE
  stale authoring/{core,mcp,react,playwright,agent-browser,plugin} and rewrite authoring/{index,cli}.
- Drop changelog.mdx + changelog sidebar. Fix sidebar, index "Authoring tools" card,
  structured-data sameAs (drop sightmap-js).
- Decide: FullStory analytics beacon keep/strip (pending user).

---
shorn 2026-07-22 (commit c30a1d0): Imported Astro site into docs/. Single-sourced Schema
reference via scripts/sync-spec.mjs (generated from spec/v1/schema.md, gitignored). Rebuilt
Authoring on Go CLI + skills; deleted 6 stale JS-ecosystem pages + changelog + scaffold-pages.
Rewrote concepts/start pages; retargeted reference/conformance pages; de-duped spec/conformance.
All URLs -> sightmap/sightmap; fixture tables corrected. Kept FS beacon (per user). Addressed
review nits (why paragraph, vs title, YAML->Schema reference rename + JSON-Schema clarification,
pager overflow). VERIFIED: pnpm install + build green (25 pages), rendering checked in local
preview (Chrome). Deferred: Netlify base-dir config for two-site monorepo -> CI/deploy commit.
