---
id: sightmap-2e85
title: Sightmap tooling for calling WebMCP interfaces
status: shorn
type: feature
priority: 1
created: '2026-09-02T17:52:09Z'
tags:
- browser
- webmcp
---

Give `sightmap browser` first-class subcommands to **enumerate and call the
WebMCP tools a page exposes**, instead of driving `document.modelContext` by hand
through `browser eval`.

## Problem / today

A growing number of pages expose callable actions to an in-browser agent via
[WebMCP](https://webmachinelearning.github.io/webmcp/) — `document.modelContext`
with `getTools()` / `executeTool(tool, args)` (tools-only today; no
resources/prompts). Sources we already hit:

- **sightkick** (sibling repo) compiles WebMCP tools from a `.sightmap` corpus and
  injects them into arbitrary sites; dogfooding those tools means calling
  `executeTool()` repeatedly.
- native browser WebMCP (behind `--enable-blink-features=ModelContext,ModelContextTesting`
  + `--enable-features=DevToolsWebMCPSupport`) and any site shipping its own tools.

Right now the only way to enumerate/call them from the CLI is a raw
`browser eval` against `document.modelContext`. That works but is verbose,
undiscoverable, and easy to get wrong (JSON-encoding args, awaiting the promise,
distinguishing "no WebMCP here" from "call returned nothing"). The
await-the-promise prerequisite already landed — `browser eval` now runs with
`awaitPromise:true` (see [sightmap-7423](/sightmap/yaks/74/sightmap-7423.md)) — so `executeTool()` returns its resolved
value instead of `{}`, which unblocks a real `call` command.

## Proposed surface

A grouped `mcp` namespace, mirroring the existing `tabs` grouping (`tabs list` /
`tabs new`), rather than more flat top-level verbs:

```
sightmap browser mcp list                       # enumerate exposed tools (name, description, input schema)
sightmap browser mcp call <tool> [--args JSON]  # invoke a tool, return its structured result
```

`list` doubles as **detection**: it must loudly report whether the page has native
WebMCP, a polyfilled `document.modelContext`, or none at all, and — when absent —
print the Chrome flags needed to enable it, in keeping with the repo's loudness
arc ([sightmap-0fb8](/sightmap/yaks/0f/sightmap-0fb8.md)). `call` marshals `--args` JSON into `executeTool`, awaits the
result, bounds it with a timeout, and prints the structured return (plus any
sightkick "guidance breadcrumbs" that come back in the result).

Naming is the main open design choice: `mcp list`/`mcp call` vs `tools
list`/`tools call` ("tools" is overloaded in this repo). Leaning `mcp`.

## Decomposition (this herd)

- [sightmap-f62a](/sightmap/yaks/f6/sightmap-f62a.md) — `mcp list` + loud modelContext detection (the readiness gate the
  rest builds on).
- [sightmap-ec05](/sightmap/yaks/ec/sightmap-ec05.md) — `mcp call` (depends on f62a for the namespace + detection helper).
- [sightmap-7a16](/sightmap/yaks/7a/sightmap-7a16.md) — browser skill + CLI usage docs for the new commands (depends on
  both).

## Related

- [sightmap-7423](/sightmap/yaks/74/sightmap-7423.md) (shorn) — eval now awaits promises; the enabling prerequisite.
- [sightmap-d0cb](/sightmap/yaks/d0/sightmap-d0cb.md) — `browser start --extensions` additivity; the loadout used to get
  sightkick + the WebMCP inspector onto a page in the first place.
- sightkick — the primary *producer* of the tools this consumes.

## Out of scope

- Multi-step / cross-document orchestration. WebMCP cross-document responses are
  unspecified (WebMCP issue #135); tools never cross a navigation. Sequencing stays
  the agent's job — we only enumerate and call one tool at a point in time.
- Resources/prompts (not in `document.modelContext` today).

## Acceptance

- `sightmap browser mcp list` on a WebMCP page prints each tool's name,
  description, and input schema (with `--json` for the full machine-readable form),
  and on a non-WebMCP page fails loudly with the flag hint.
- `sightmap browser mcp call <tool> --args '{...}'` invokes the tool through the
  standard WebMCP surface, awaits, and returns its structured result.
- Live-verified end to end against a sightkick-injected corpus (e.g. the search
  example) and, if reachable, native browser WebMCP.
- Browser skill + `browser` usage teach the commands.
</content>
</invoke>

#### 2026-09-03T03:51:12Z

All three children shorn; feature PR #315 up (mcp list/call + detection + docs, generic framing). Remaining: live-verify against a real WebMCP page — spawned as a standalone yak, gates the #315 merge. Herd complete pending that smoke test.