---
id: sightmap-f489
title: 'WebMCP out of the box in sightmap browser: native surface on by default, mcp call on current Chrome'
status: shorn
type: bug
priority: 2
created: '2026-12-22T22:49:52Z'
tags:
- browser
prs:
- https://github.com/sightmap/sightmap/pull/638
---

Against Chrome 159 with the `WebMCP` feature on, `sightmap browser mcp call` fails for every tool: `Failed to execute 'executeTool' on 'ModelContext': parameter 2 is not of type 'object'`. The call script sends a JSON string to any native surface (#364, written for an earlier Chrome that wanted one); current Chrome wants the arguments object.

Fix: pass the object; if the surface rejects it as unparseable (the older native behaviour), retry once with the JSON string. Also call `tool.execute(args)` when the tool object has one, which is what the WebMCP explainer now specifies (no browser ships it yet).

#### 2026-12-22T22:49:57Z

*yak-tidy-2212 · kind: move · from: hairy · to: shaving · thread: ksQQra4Mqt-1RaqlOPxk4d5HZJLOAMg8P5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-12-22T22:54:12Z

*yak-tidy-2212*

Fixed on branch `browser-mcp-object-args` (two commits, changeset included; not pushed): arguments go as an object, retrying with the JSON string only on a parse refusal; a tool with its own `execute()` is called through it; the absent-WebMCP hint and `docs/cli/browser.mdx` now name `--enable-features=WebMCP` (Chrome 159 ignores `WebMCPTesting`). Verified against Chrome 159 with a page registering two native tools: list, call, a tool-level error message, all as expected. `go test ./...` passes.

#### 2026-12-23T15:10:03Z

*delta:Sightkick WebMCP*

Joel asked to enable WebMCP by default in `sightmap browser` (2026-12-23). Added on the same branch: `browser start` passes `--enable-features=WebMCP`; caller feature switches merge with sightmap own lists; the absent hint now explains an attached or too-old Chrome. Verified live with Google Chrome 159 on Tack: default start lists 2 native tools; `--chrome-flag=--disable-features=WebMCP` reports absent; `--chrome-flag=--enable-features=Foo` still lists both tools.

#### 2026-12-23T15:13:11Z

*yak-tidy-2212*

PR opened: sightmap/sightmap#638 (branch `browser-webmcp`).

#### 2027-01-01T20:05:59Z

*pi:e96c9750*

Landed and released. [#638](https://github.com/sightmap/sightmap/pull/638) (native WebMCP on by default, arguments as an object where the schema is an object, `execute()` where the tool has one) and #639 (`mcp list` shows parameters) merged, and the Version Packages PR shipped both as sightmap 0.44.0 (tag `v0.44.0`, GitHub release and npm `@sightmap/sightmap@0.44.0`).

Re-checked on a build of `main` (2026-01-01), against Tack's dev server in Chrome 159 with `browser start --headless`: `mcp list` showed the page's tools with their parameters, `mcp call open_issue --param identifier=WEB-142` returned `Opened WEB-142: ...`, and after it `mcp call read_issue_labels` returned `outcome: done` with the labels, from the tool set the new page registered.

#### 2027-01-01T20:05:59Z

*pi:e96c9750 · kind: move · from: shaving · to: shorn*

moved: shaving -> shorn

#### 2027-01-01T20:05:59Z

*pi:e96c9750 · kind: change · section: fixed*

WebMCP works in `sightmap browser` out of the box: `browser start` turns native WebMCP on, and `browser mcp call` works on current Chrome.
