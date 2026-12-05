---
id: sightmap-sk02
title: Round out sightmap standalone-plugin manifests (Cursor/Gemini + version sync)
status: shorn
type: chore
priority: 4
created: '2026-07-24T00:00:00Z'
tags:
- skills
- plugin
- packaging
---

Deferred from sk01 / PR feat/skills-layout-and-plugin. The standalone sightmap
plugin shipped with only Claude (.claude-plugin/{plugin,marketplace}.json) and
Codex (.codex-plugin/plugin.json) manifests, both skills-only (no MCP).

To do:
- Decide whether to add Cursor (.cursor-plugin/plugin.json) and Gemini
  (gemini-extension.json) manifests. Skipped initially because sightmap is
  skills-only + MCP-less, and Gemini extensions are MCP-centric — unclear a
  skills-only Gemini extension is meaningful. Confirm the schemas before adding
  (don't fabricate). Mirror subtext's manifest set if they make sense.
- Plugin manifest versions are hardcoded 0.13.1 with no tag-sync. The sightmap
  release is tag-driven (goreleaser + npm publish sync version from the tag) and
  does NOT touch these manifests, so they will drift. Consider a
  sync-manifest-versions style step (cf. subtext/scripts/sync-manifest-versions.mjs)
  or wire into the release flow. Low urgency (cosmetic metadata).

---
shaving 2026-07-24: ALSO fold in a parallel fix for the sightmap-side generator
(go/skills/internal/gen/main.go): it copies each canonical skill but never
removes a go/skills/<name> whose canonical source was renamed/dropped -> stale
committed copy. LOW impact (never shipped: npm ships from canonical skills/, the
binary embeds via the explicit //go:embed list; the CI drift check does not catch
it because generate never touches the orphan). Cheap symmetric fix: sweep
non-source-backed dirs (or clean-then-copy) in the generator. Bundle with the
cursor/gemini manifest work in one sightmap follow-up PR.

---
shaving 2026-07-24 (cont): sightmap follow-up PR #7 opened (chore/skills-followups):
- generator orphan sweep (fixes the analogous stale-copy bug; CI drift now catches it)
- Cursor manifest added; Gemini deliberately skipped (MCP-only, no skills concept)
- scripts/sync-plugin-versions.mjs; manifests + go/npm/package.json bumped 0.13.1 -> 0.14.0
All sk02 items addressed. Shear once #7 merges.

---
shaving 2026-07-24: Changesets adopted for sightmap (Option B) — PR #8, stacked on
#7 (base chore/skills-followups). Root package.json (workspace scoped to go/npm),
.changeset/ config+README, changesets.yml (version-PR only; manual tag preserved
because GITHUB_TOKEN-pushed tags do not trigger the tag-driven release.yml).
sync-plugin-versions.mjs renamed -> sync-manifest-versions.mjs and aligned with
subtext (in #7). Docs: AGENTS.md Releasing section + CONTRIBUTING.md. Validated
dry-run changeset version -> bump + CHANGELOG + manifest sync, reverted.
Merge order: #7 then #8. Both yaks (sk01/sk02) ready to shear once merged.
