---
id: sightmap-d116
title: lint [multi-instance-no-property] fires on components that match exactly one node
status: shorn
type: bug
priority: 3
created: '2026-09-03T03:17:23Z'
tags:
- lint
---

Surfaced in a fresh sightkick E2E. 'sightmap lint' flagged TaskApp and TaskList with [multi-instance-no-property] purely from selector shape (a container-ish selector), even though 'sel-probe' confirms each matches exactly 1 live node. Harmless under --warn-only but noisy/misleading. Suggestion: reconcile the heuristic against an actual match count (live probe or an offline snapshot) before warning, so single-match components don't trip it.

#### 2026-09-03T03:35:25Z

Shipped: PR #313, stacked on #312 (stack #314). Root cause: CLI 'lint' defaulted to the static heuristic; the lib already suppresses via LintWithCounts when count==1, but the CLI only fed counts with --snapshot/--all-snapshots. Fix: lint now auto-reconciles against .sightmap/snapshots/ by default (extracted resolveLintTreeFiles, unit-tested); missing snapshots/ dir no longer errors. Docs + changeset (patch). Local-only, framed generically (no sightkick). Note: static heuristic still fires when NO captures exist — a live-probe reconcile could be a follow-up, but the offline-snapshot path resolves the reported case.