---
id: sightmap-e100.2
title: Scaffold repo shell
status: shorn
type: chore
priority: 1
created: '2026-07-22T14:15:00Z'
parent: sightmap-e100
depends_on:
- sightmap-e100.1
tags:
- merge
---

Commit 1. The shared shell before any content:

- One `LICENSE` (MIT / Fullstory — all three repos byte-identical).
- Top-level `README.md` orienting to `spec/`, `go/`, `docs/`, `web/`.
- Root `AGENTS.md` (fold in spec/CLAUDE.md content, monorepo-wide); drop CLAUDE.md.
- Unified `.gitignore` (common: .DS_Store, node_modules/, dist/, .env*, *.tsbuildinfo;
  local tooling: .yaks/, .agents/, .claude/; scoped: .astro/, public/og*, go binaries,
  .session, npm/vendor/).
- Governance: CONTRIBUTING/SECURITY/SUPPORT/MAINTAINERS at root.
- `maintainers/` playbooks (from spec/docs/maintainers/*).
- `.github/`: unified ISSUE_TEMPLATE, PULL_REQUEST_TEMPLATE, CODEOWNERS (workflows land in .7).
- `git rm` all committed .DS_Store; do not carry spec/proposals/ or docs/superpowers/.
- Repo-link sweep: rewrite all github.com/sightmap/{spec,docs,sightmap-cli} -> github.com/sightmap/sightmap
  across SECURITY.md, CONTRIBUTING, READMEs, issue-template config, astro editLink/social, npm pkg urls, etc.

---
shorn 2026-07-22 (commit feccac7): Scaffold committed — LICENSE, README, AGENTS.md
(monorepo map), CONTRIBUTING/SECURITY/SUPPORT/MAINTAINERS, maintainers/ playbooks
(releasing reworked for spec+go+two-sites), .github templates+CODEOWNERS+PR template,
unified .gitignore. All repo links -> sightmap/sightmap; changelog refs -> GitHub Releases.
.yaks/ + .agents/ confirmed gitignored (excluded from commit). Root-level repo-link sweep
in governance done; per-area link sweeps (astro config, npm pkg) happen in .4/.5.
