---
id: sightmap-c642.11
title: Final docs/skills/README re-sync to the new surface
status: shorn
type: task
priority: 3
created: '2026-07-24T21:12:34Z'
parent: sightmap-c642
depends_on:
- sightmap-c642.3
- sightmap-c642.10
---

After the surface settles: reconcile docs/ (cli reference structure), both skills, go/README.md, and the go/skills embedded mirror (go generate). Nothing references removed commands. Add: (a) the browser-use vs authoring taxonomy, (b) the vocab-harmonization table (tab vs subtext-live 'view' vs chrome-devtools 'page'; snapshot==live-view-snapshot; inspect==live-view-inspect; capture vs subtext capture_status one-liner), (c) align sightmap-browser skill with subtext-live guidance: snapshot-first for observation, screenshot for visual evidence (with focus/clip), inspect for authoring only. CI drift check must pass.

#### 2026-07-25T23:46:49Z

PR opened as #27 (branch docs/resync-cli-surface). Removed --launch/--compact/browser-launch; added cli/devtools page + nav + card, screenshot clip flags, glossary tab/session/collector, sightmap-browser skill console/network+clip+orientation (regen go/skills mirror); fixed go-library retired Session API -> Corpus, go/README iterate->snapshot --coverage & snapshot --all->capture --all. Scoured all docs/skills/READMEs for stale tokens - clean.