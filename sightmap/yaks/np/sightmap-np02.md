---
id: sightmap-np02
title: npm wrapper - lazy first-run binary download (unblock npm 11 script-blocking)
status: shorn
type: chore
priority: 2
created: '2026-07-23T18:40:00Z'
tags:
- npm
- release
commit: a8bfd61
---

npm 11 blocks postinstall by default, so @sightmap/sightmap@0.13.0 installs without ever
downloading its binary (the CLI is non-functional after a plain install). Fix: remove the
postinstall hook and fetch the binary lazily on first run instead.

Plan:
- Remove "postinstall" from go/npm/package.json scripts; drop install.js from files.
- New go/npm/resolve-binary.js: ensureBinary() returns a cached binary path
  (~/.cache/sightmap/<version>/, XDG-aware; LOCALAPPDATA on Windows), else downloads the
  matching goreleaser asset from the v<version> GitHub release, extracts, atomic-renames
  into place. Honor SIGHTMAP_BINARY to point at a supplied binary (CI / air-gapped).
- Rewrite go/npm/bin/sightmap.js to await ensureBinary() then exec the binary.
- Delete go/npm/install.js.
- Update README wording: "at install time" -> "on first run"; document SIGHTMAP_BINARY.

Notes:
- Needs a follow-on release (v0.13.1) to take effect for published users.
- Follow-up migration to optionalDependencies tracked in [sightmap-np01](/sightmap/yaks/np/sightmap-np01.md).

---
shorn 2026-07-23: Done as planned. Removed the postinstall hook and install.js; binary is
now fetched lazily on first run via new go/npm/resolve-binary.js (ensureBinary), cached
per-user under ~/.cache/sightmap/<version> (SIGHTMAP_CACHE_DIR override; LOCALAPPDATA on
Windows). SIGHTMAP_BINARY bypasses the download. Updated bin/sightmap.js, package.json
(scripts field dropped), README. Verified locally against the real v0.13.0 release: fresh
download runs "sightmap version 0.13.0", second run is a cache hit, SIGHTMAP_BINARY override
works. Shipped in PR #4 (commit a8bfd61); needs a v0.13.1 tag to reach published users.
Follow-up migration to optionalDependencies remains open in [sightmap-np01](/sightmap/yaks/np/sightmap-np01.md).
