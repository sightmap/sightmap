---
id: sightmap-e5cb
title: Live-verify browser mcp list/call against a real WebMCP page
status: shorn
type: task
priority: 2
created: '2026-09-03T03:51:12Z'
tags:
- browser
- webmcp
---

Remaining acceptance check for the mcp tools shipped in PR #315 (feat/browser-mcp-tools). Only the pure helpers are unit-tested; the enumerate/call paths against a live document.modelContext were NOT run in-env. Do: browser install; browser start with --chrome-flag=--enable-blink-features=ModelContext,ModelContextTesting --chrome-flag=--enable-features=DevToolsWebMCPSupport; on a page that registers WebMCP tools, confirm 'mcp list' shows them (native marker) + --json schemas, re-lists after a client-side route change, exits loudly on a non-WebMCP page; 'mcp call <tool> --args {…}' returns the structured result + surfaces guidance, and errors cleanly on unknown tool / thrown tool. Do before merging #315.

#### 2026-09-03T14:03:25Z

Scope grew with PR #315's reshape (commit 584ed28): live pass should also confirm mcp call unwraps the CallToolResult envelope (guidance/ok shown as parsed JSON), exits non-zero on isError, and that --param k=v works and merges over --args. Ideal fixture: a sightkick-injected page (tools on document.modelContext) — verifies the exact producer→driver path the sightkick#7 stack depends on.