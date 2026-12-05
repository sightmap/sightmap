---
id: sightmap-68cc
title: 'browser start: extension not re-extracted when content changes without a manifest version bump'
status: hairy
type: bug
priority: 2
created: '2026-11-05T17:22:10Z'
tags:
- extension
- browser
---

`ensureExtension` ([go/cmd/sightmap/extension_extract.go](code:go/cmd/sightmap/extension_extract.go)) re-extracts `~/.sightmap/extension` only when the embedded `manifest.json` version differs from the one on disk. Content can change without a version bump: v0.36.0 changed `content.js` (SEP-0017 object extracts via `lowerExtract`, 32K to 37K) but kept manifest version `0.1.20`, so a machine that had extracted an older `0.1.20` kept the old `content.js`.

Symptom: overlay tooltips show component names but no properties (the old `resolveExtract` returns null for `{from: ...}` extracts), while `sightmap snapshot` (the Go resolver) shows them.

Workaround: `browser stop; rm -rf ~/.sightmap/extension; browser start`.

Fix: key the check on a content hash of the embedded extension, or bump the manifest version in release tooling.

Still true on `main` at 1e5967e (manifest version 0.1.24, version-only comparison).

Related: [sightmap-1bde](/sightmap/yaks/1b/sightmap-1bde.md) hit the same class once and was fixed by a manual version bump; [sightmap-49ca](/sightmap/yaks/49/sightmap-49ca.md) item 1 is the server's corpus `version`, a different thing.

Moved from the surveyor farm (survey-0e3a), found on homedepot.
