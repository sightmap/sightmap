---
id: sightmap-f62a
title: browser mcp list — enumerate WebMCP tools exposed on the page (+ loud modelContext detection)
status: shorn
type: feature
priority: 1
created: '2026-09-02T21:29:25Z'
parent: sightmap-2e85
tags:
- browser
- webmcp
---

Add `sightmap browser mcp list`: enumerate the WebMCP tools the current page
exposes via `document.modelContext.getTools()`, and print each tool's name,
description, and input schema. This is the readiness gate the rest of the herd
([sightmap-ec05](/sightmap/yaks/ec/sightmap-ec05.md), [sightmap-7a16](/sightmap/yaks/7a/sightmap-7a16.md)) builds on, so land it first.

## Behavior

- Enumerate through the standard surface: `await document.modelContext.getTools()`,
  map each to `{ name, description, inputSchema }`. Human-readable table by
  default; `--json` for the full machine-readable form (whole schema, unabridged).
- Runs over the existing CDP eval path (now that eval awaits promises —
  [sightmap-7423](/sightmap/yaks/74/sightmap-7423.md)), so no new transport.

## Detection / loudness (the important half)

`list` must distinguish three states and never conflate them (repo loudness arc,
[sightmap-0fb8](/sightmap/yaks/0f/sightmap-0fb8.md)):

1. **native WebMCP** present,
2. **polyfilled** `document.modelContext` (e.g. sightkick's spec-shaped polyfill),
3. **absent** — no `document.modelContext` at all.

On (3) fail loudly (non-zero exit) with an actionable hint: the Chrome flags that
enable native WebMCP —
`--enable-blink-features=ModelContext,ModelContextTesting` and
`--enable-features=DevToolsWebMCPSupport` — and a pointer that an injected
runtime (sightkick) also satisfies it. An empty tool array on a page that *does*
have `modelContext` is a distinct, non-error "0 tools here" message, not the same
as absent.

## Acceptance

- On a sightkick-injected page (e.g. the `search` example), `mcp list` returns the
  registered tool names with schemas; re-running after a client-side route change
  reflects the per-view re-registration.
- On a page with no WebMCP, exits non-zero with the flag hint.
- `--json` emits the full input schema verbatim.
- Live-verified against a real `sightmap browser` session.
</content>

#### 2026-09-03T03:50:57Z

Shipped in PR #315 (feat/browser-mcp-tools). 'browser mcp list' enumerates document.modelContext tools; native-vs-polyfilled via [native code] check on getTools; absent → loud error with the Chrome-flag hint. --json emits full schemas. Unit-tested (pure helpers); live-verify tracked separately.