---
id: sightmap-3ef5
title: Fix dead Further-reading pointers in the authoring skill (go/README.md, docs/reference.md)
status: shorn
type: bug
priority: 2
created: '2026-08-25T01:40:34Z'
parent: sightmap-faa7
tags:
- skills
- docs
source: https://github.com/sightmap/sightmap/issues/267
---

The authoring SKILL's "Further reading" block points to two paths that are
unreachable in an installed/vendored skill - and one of them does not exist at
all anymore. This is the mechanism by which the component-model docs (where
`children:` and `$ref` are actually documented) were invisible to the external
agent.

## Evidence
- The block (SKILL.md L18-22) defers to "`go/README.md`" for a quickstart and
  "`docs/reference.md`" as "the full authoring reference (coverage model,
  component model, ...)".
- The installed/vendored skill ships ONLY `SKILL.md` (verified in both the
  canonical `skills/sightmap-authoring/` and the vendored
  `subtext/skills/sightmap-authoring/` - one file each). So `go/README.md` (which
  exists in-repo) is not reachable when installed.
- `docs/reference.md` does NOT exist anywhere. The docs were reorganized into
  `docs/reference/*.mdx` (schema.md, glossary, go-library, ...) plus
  `docs/authoring/overview.mdx`. The pointer is dead even in-repo.

## Fix options (pick per what should be canonical)
- Fold the essential component-model + coverage-model content into SKILL.md so
  the skill is self-contained (preferred - the skill is what actually ships).
- And/or repoint "further reading" at a stable PUBLISHED URL (docs.sightmap.org
  reference/authoring pages) rather than repo-relative paths that don't travel
  with an installed skill.
- Whatever is chosen, no dangling repo-relative path should remain in the
  shipped skill.

Related: [sightmap-84b4](/sightmap/yaks/84/sightmap-84b4.md) ("authoring skill should teach the views: schema") is the
same class of skill-self-containment gap.

#### 2026-08-25T16:12:30Z

Shipped in PR #269 (https://github.com/sightmap/sightmap/pull/269), stacked atop #268 (base skill/component-model-266), Closes #267. Rewrote the Further-reading block: dropped dead go/README.md + docs/reference.md pointers, point to docs.sightmap.org. Nothing to fold in (go/README = install/quickstart already in the skill; docs/reference.md never existed). Redundancy check across both skills came back clean.