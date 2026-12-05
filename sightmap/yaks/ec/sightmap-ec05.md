---
id: sightmap-ec05
title: browser mcp call — invoke an exposed WebMCP tool via executeTool
status: shorn
type: feature
priority: 1
created: '2026-09-02T21:29:25Z'
parent: sightmap-2e85
depends_on:
- sightmap-f62a
tags:
- browser
- webmcp
---

Add `sightmap browser mcp call <tool> [--args JSON]`: invoke a WebMCP tool the
page exposes and return its structured result. Depends on [sightmap-f62a](/sightmap/yaks/f6/sightmap-f62a.md) for the
`mcp` namespace and the shared modelContext-detection helper.

## Behavior

- Resolve `<tool>` by name against `getTools()`, then
  `await document.modelContext.executeTool(tool, args)`.
- `--args` takes a JSON object, decoded and passed as the tool arguments; validate
  it parses before calling, and surface a clear error when the tool name isn't
  among the exposed tools (list the available names, à la the detection helper).
- Await + bound the call with a timeout (eval already runs `awaitPromise:true` and
  the CLI bounds eval at ~30s — [sightmap-7423](/sightmap/yaks/74/sightmap-7423.md)); print the resolved structured
  result. `--json` for the raw value.
- Surface sightkick-style **guidance breadcrumbs** if present in the result
  (e.g. `after_navigation`: "consider `list_results` next") rather than dropping
  them — that's how the agent sequences multi-step flows.

## Notes / edges

- One tool at a single point in time; no navigation crossing (cross-document
  responses are unspecified — WebMCP #135). If a tool itself triggers client-side
  navigation (like sightkick `search`), the call returns before/around it and the
  agent re-runs `mcp list` on the new view — document this, don't try to chase it.
- A tool that throws should report the error loudly with the tool name and args,
  not a bare `{}`.

## Acceptance

- `mcp call search --args '{"query":"ATL to LHR"}'` on the sightkick `search`
  example fills + clicks through the real UI and returns the structured result +
  any breadcrumbs.
- Unknown tool name / malformed `--args` fail with actionable messages.
- Live-verified against a real `sightmap browser` session.
</content>

#### 2026-09-03T03:50:57Z

Shipped in PR #315. 'browser mcp call <tool> --args JSON' resolves by name + executeTool; not-found lists names; thrown error reported distinctly; result printed (breadcrumbs surfaced). normalizeMCPArgs + mcpCallScript unit-tested.