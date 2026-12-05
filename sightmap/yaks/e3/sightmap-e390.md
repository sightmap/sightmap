---
id: sightmap-e390
title: 'Docs: stale hardcoded CLI version (0.13.1) in glossary + cli/integrate'
status: hairy
type: docs
priority: 3
created: '2026-07-26T02:16:56Z'
tags:
- docs
---

docs/reference/glossary.mdx states 'The current CLI/npm release is 0.13.1' and docs/cli/integrate.mdx shows 'version: 0.13.1' / 'sightmap version 0.13.1' in example output, while npm latest is 0.15.0+. Fix: drop the hardcoded version claim from the glossary (point to 'sightmap version' / npm instead) and either genericize or stop pinning the version in example CLI output so it doesn't drift every release. Found by Chip's eval (staleness note).
