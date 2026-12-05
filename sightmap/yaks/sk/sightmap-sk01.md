---
id: sightmap-sk01
title: Pull sightmap skills + tooling into the subtext fold (implicit install)
status: shorn
type: feature
priority: 2
created: '2026-07-24T00:00:00Z'
tags:
- skills
- subtext
- packaging
---

Goal: a Subtext user gets the sightmap skills automatically, largely as-is, with
no binary required at install time. Sightmap skills also become installable as a
standalone plugin (browser-use agent, no subtext).

Decisions (agreed with joel):
- Layout 2: canonical skills move to repo-root skills/ in the sightmap repo.
  go:embed cannot reach outside the go/ module and cannot follow symlinks, so a
  committed generated copy lives at go/skills/ (mirrors the docs schema.md
  generated-and-checked-in convention). A go generate step + CI drift-check keep
  them in sync.
- Keep sightmap- skill names when vendored into subtext (useful namespacing).
- No kernel/wrapper refactor of the skills; ship them as-is.
- Vendor transport: reuse the existing @sightmap/sightmap npm package (add
  skills/ to its files array; generator copies repo-root skills/ into the meta
  package). Subtext adds @sightmap/sightmap as a pinned devDependency and a sync
  script copies node_modules/@sightmap/sightmap/skills/sightmap-* into
  subtext/skills/sightmap-*. No new npm package, so no new trusted-publisher
  registration. Tarball-from-tag is the no-npm fallback.
- Skill text tweak: detect-then-install framing (agent installs the CLI if not on
  PATH); npm baseline in user-facing text (not pnpm); npx only for one-off.
- New thin subtext glue skill (subtext-sightmap) pointing at sightmap-authoring /
  sightmap-browser and explaining that a project .sightmap/ feeds review-open's
  sightmap/memory params. Start simplest; grow recipes later.
- Docs/AGENTS.md in both repos updated so deploy/install is clear to humans+agents.

Sequencing: sightmap PR (this) + release tag (> 0.13.1) lands FIRST; subtext PR
pins that release. Verify/live skills are out of scope for now.

PR 1 (sightmap) scope:
- [ ] move skills/ to repo root (git mv from go/skills)
- [ ] go generate tool + //go:generate directive; committed go/skills copies; embed.go stays
- [ ] root plugin manifests (.claude-plugin/plugin.json + marketplace.json; mirror codex/cursor/gemini)
- [ ] go/npm/package.json files += skills/; build-npm-packages.mjs copies repo-root skills into meta
- [ ] skill-text: detect-then-install + npm/npx guidance
- [ ] docs: README.md (root), go/README.md links, AGENTS.md deploy/install section
- [ ] CI: go.yml paths += skills/**, drift-check step
- [ ] validate: go build/test, go generate drift clean

PR 2 (subtext) scope:
- [ ] devDep @sightmap/sightmap pinned to the new release
- [ ] scripts/sync-sightmap-skills.mjs (+ .vendored-from marker), wired into version-packages
- [ ] commit initial vendored sightmap-authoring / sightmap-browser
- [ ] new subtext-sightmap glue skill + using-subtext / setup-plugin mentions
- [ ] AGENTS/README note on how skills are vendored (for maintainers) + what users get

---
shaving 2026-07-24: Both PRs built, validated, and pushed.

PR 1 (sightmap) — branch feat/skills-layout-and-plugin, pushed to
sightmap/sightmap. Commit dcf1c94. Done:
- Moved skills to repo-root skills/ (git mv). Canonical there.
- go/skills/internal/gen/main.go + //go:generate in embed.go; committed go/skills
  copies; verified go generate is idempotent + byte-identical to canonical.
- .claude-plugin/{plugin.json,marketplace.json} + .codex-plugin/plugin.json
  (skills-only, no MCP). Deliberately SKIPPED cursor/gemini manifests (skills-only
  + MCP-less schema uncertain) — flagged for joel.
- go/npm/package.json files += skills/; build-npm-packages.mjs copies repo-root
  skills into meta. Verified via npm pack --dry-run (skills in tarball).
- Skill text: detect-then-install + npm baseline / npx one-off.
- Docs: README.md, go/README.md links (-> ../skills), AGENTS.md.
- CI: go.yml paths += skills/**, drift-check step (git status --porcelain to
  catch untracked too).
- Validated: gofmt clean, go build, full go test (incl browser) green, skills
  install smoke test.
- Plugin manifest versions hardcoded 0.13.1 — no auto-sync from tag yet (sightmap
  release is tag-driven; these manifests aren't synced). Minor drift risk; note.

PR 2 (subtext) — branch feat/vendor-sightmap-skills, pushed to fullstorydev/subtext.
Commit 3f2e55d. Done:
- scripts/sync-sightmap-skills.mjs (resolves pinned @sightmap/sightmap devDep,
  copies skills/sightmap-*, writes .sightmap-vendored.json). npm run vendor-skills.
  Validated happy path (sandbox fake pkg) + error path (dep absent) + prefix filter.
- Seeded skills/sightmap-{authoring,browser} from local sightmap canonical
  (byte-identical). .sightmap-vendored.json marker = provisional/"unreleased".
- New subtext-sightmap bridge skill; surfaced in using-subtext + setup-plugin.
- README maintainer section on vendoring. Changeset (minor).

BLOCKING / post-release finalization (subtext PR can't fully land until sightmap
publishes skills):
- joel: open+merge sightmap PR 1, then cut a tag > 0.13.1 (recommend v0.14.0 —
  minor, new feature). Release workflow ships skills in @sightmap/sightmap; NO new
  trusted-publisher registration (reuses existing package).
- then subtext: npm i --save-dev @sightmap/sightmap@0.14.0; npm run vendor-skills
  (confirm zero diff vs seeded); wire vendor-skills into version-packages; update
  .sightmap-vendored.json (auto). Then open+merge subtext PR 2.

---
shaving 2026-07-24 (cont): Shipped end to end.
- sightmap PR #6 merged to main; v0.14.0 tagged + released; release workflow
  green; @sightmap/sightmap@0.14.0 published WITH skills (verified: install ships
  skills/sightmap-{authoring,browser}).
- subtext: pinned @sightmap/sightmap@0.14.0 (exact), npm run vendor-skills = ZERO
  content drift vs seed (only marker version/timestamp changed) -> seed matched
  release. Committed lockfile + new .gitignore (node_modules). vendor-skills kept
  MANUAL (release.yml has no install step; not wired into version-packages).
- subtext PR #12 opened (MERGEABLE): https://github.com/fullstorydev/subtext/pull/12
Remaining: joel review+merge PR #12. Then sk01 is shorn. Deferred cursor/gemini
manifests + manifest version-sync tracked in sk02.

---
shaving 2026-07-24 (cont): Cursor Bugbot flagged stale vendored skills on
rename/drop in subtext sync script. FIXED on PR #12 (commit abf03e0): sweep the
whole sightmap-* namespace before copying; validated stale dir removed +
first-party skills preserved. Awaiting review/merge of #12.
