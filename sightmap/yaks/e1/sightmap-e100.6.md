---
id: sightmap-e100.6
title: Import web marketing splash
status: shorn
type: feature
priority: 2
created: '2026-07-22T14:15:00Z'
parent: sightmap-e100
depends_on:
- sightmap-e100.2
tags:
- merge
- web
---

Commit 5. React/Vite splash (sightmap.org) under `web/`, own netlify.toml + base dir.
Its `.sightmap/app.yaml` dogfood comes along. Confirm deployment/base-dir mechanics so
docs + web can be two Netlify sites off one repo.

---
shorn 2026-07-22 (commit 3be705e): Imported React/Vite site into web/ (self-contained:
package.json, netlify.toml, lockfile). Rewrote CTASection Get Started around Go CLI + skills
(dropped init/react/mcp/plugin/playwright). Repo links -> sightmap/sightmap; updated dogfood
.sightmap description. Trimmed package.json (dropped validate scripts + ajv/js-yaml, renamed
sightmap-web, regenerated lock). Kept password gate + FS beacon + fonts. VERIFIED: install +
tsc -b + vite build pass; rendering checked in local preview, no stale strings. Netlify
base-dir config still deferred to CI/deploy (e100.7).
