---
id: sightmap-0a5e
title: Fix overlay reload loop flooding the captured console
status: shorn
type: bug
priority: 2
created: '2026-07-26T01:29:53Z'
---

The extension's version poll read /sightmap/version as raw text and compared it against the parsed bare version string, so it never matched and re-fetched every 4s — spamming the console devtool and thrashing the overlay. Fixed background.js to parse the JSON and compare data.version. Also removed the post-install chrome.runtime.reload() step (it was unnecessary since browser start always relaunches Chrome with --load-extension, and could leave the content script uninjected after a version bump). Bumped extension manifest to 0.1.18 so existing installs re-extract. Verified end-to-end on burrito upgrade path: overlay present, 0 spam, loaded stable. Shipped in PR #30.
