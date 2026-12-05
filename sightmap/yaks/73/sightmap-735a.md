---
id: sightmap-735a
title: 'mcp call: native document.modelContext wants args as a JSON string (0.31.0 bug)'
status: shorn
type: bug
priority: 1
created: '2026-09-03T15:49:58Z'
tags:
- browser
- webmcp
---

Shipped in 0.31.0 (#315): mcp call passes tool args to executeTool as a JS object. Native Chrome modelContext requires args as a JSON string (and returns the CallToolResult as a JSON string); a JS polyfill takes/returns objects. So mcp call works on the polyfill but fails on native with 'Failed to parse input arguments'. Surfaced by sightkick#8's cmd_call_webmcp.go (ctx.__sightkickPolyfill ? args : JSON.stringify(args)). Fix generically: detect native via executeTool reading as [native code] (same heuristic mcp list uses) and JSON.stringify args on native. Result-string direction was already handled in #315. Unblocks harmonizing sightkick --via webmcp to delegate to 'sightmap browser mcp call'.

#### 2026-09-03T15:58:30Z

Fixed in PR #364 (fix/mcp-call-native-args). mcp call now detects the native surface (executeTool reads as [native code]) and JSON.stringify's args for native document.modelContext; result-string direction was already handled. Test asserts the script branches + stringifies. Ready to merge → release. Unblocks sightkick#11 (draft) which delegates --via webmcp to this. Live-verify still folds into e5cb.