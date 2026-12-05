---
id: sightmap-33cd
title: 'mcp call: render WebMCP CallToolResult envelope + --param + scriptable exit'
status: shorn
type: feature
priority: 1
created: '2026-09-03T13:59:27Z'
tags:
- browser
- webmcp
---

Layer into PR #315 (feat/browser-mcp-tools, unmerged) so 'sightmap browser mcp call' can fully drive a page's WebMCP tools — including sightkick's, which register on document.modelContext — and thereby replace sightkick's own 'call' command (sightkick#7). Needs: (1) unwrap the standard CallToolResult envelope {content:[{type,text}], isError, structuredContent} — sightkick's polyfill returns its ToolResult (ok/guidance) JSON-stringified inside content[0].text, and native Chrome returns the same shape — so print the parsed content/guidance instead of a stringified blob; (2) non-zero exit when isError, for scriptability parity with sightkick call's ok:false; (3) --param k=v (repeatable, JSON-or-string) merged over --args, matching sightkick call's ergonomics. Enables the plan: reshape 315 -> sightmap release -> stacked sightkick PR atop #7 dropping 'sightkick call'.

#### 2026-09-03T14:02:58Z

Done — pushed to feat/browser-mcp-tools (PR #315), commit 584ed28. mcp call now: unwraps the CallToolResult envelope (content/isError/structuredContent) so sightkick's ToolResult ok/guidance render as parsed JSON not a stringified blob; exits non-zero on isError (scriptable, parity with sightkick call's ok:false); accepts repeatable --param k=v (JSON-or-string) merged over --args (parity with sightkick call --param). Tests: buildMCPArgs, renderCallResult (envelope unwrap + isError), mcpCallScript. Docs + skill + usage updated; changeset reworded; embedded skill regenerated. Live-verify still tracked by e5cb. Unblocks: sightmap release -> stacked sightkick PR atop #7 that drops 'sightkick call' for 'sightmap browser mcp call'.

#### 2026-09-03T14:32:23Z

Follow-up landed on the same PR #315 (commit 7a89bb9): normalize the native WebMCP result shape. Native document.modelContext returns the CallToolResult as a JSON string (polyfill returns an object) — mcp call now JSON.parses the native string in-page and renderCallResult defensively unwraps a string-wrapped envelope, so isError + content/guidance render identically for native and polyfilled tools. Without it, native results printed as an escaped blob and never tripped the non-zero exit. Tests added. #315 is MERGEABLE/CLEAN; changeset (minor) intact → drives the next release after 0.30.0.