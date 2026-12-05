---
id: sightmap-7a16
title: browser skill + CLI docs for the mcp list/call commands
status: shorn
type: docs
priority: 2
created: '2026-09-02T21:29:25Z'
parent: sightmap-2e85
depends_on:
- sightmap-f62a
- sightmap-ec05
tags:
- skills
- webmcp
---

Once `mcp list` ([sightmap-f62a](/sightmap/yaks/f6/sightmap-f62a.md)) and `mcp call` ([sightmap-ec05](/sightmap/yaks/ec/sightmap-ec05.md)) land, teach them.
This repo is strict about skill/doc sync (see the batch of authoring/browser skill
yaks), so treat the docs as part of "done," not a follow-up.

## Surfaces to update

- **`browser` usage** (`browserUsage()` in `go/cmd/sightmap/cmd_browser.go`) — add
  the `mcp list` / `mcp call` lines to the help block.
- **browser skill** (`skills/sightmap-browser/`, canonical; the `go/skills/`
  copy is generated — `go generate ./skills/...`, never hand-edit) — a short
  section on enumerating and calling exposed WebMCP tools, framed as a
  corpus-adjacent capability: when a page carries a sightkick corpus or native
  WebMCP, prefer named `mcp call` over blind click/fill.
- Any CLI reference page in `docs/` that lists browser subcommands.

## Content to cover

- The two commands + `--json` / `--args`.
- The detection story: native vs polyfilled vs absent, and the Chrome flags that
  turn native WebMCP on (cross-link the sightkick end-to-end loadout — overlay +
  sightkick dist + WebMCP inspector, all absolute paths — from [sightmap-d0cb](/sightmap/yaks/d0/sightmap-d0cb.md)).
- The one-tool-at-a-point-in-time model and breadcrumb-driven sequencing; no
  cross-navigation orchestration.

## Acceptance

- `browser` help lists the commands; skill teaches them; doc-sync / embedded-skills
  drift check stays green (CI fails on drift).
</content>

#### 2026-09-03T03:50:57Z

Shipped in PR #315. browserUsage() + browser skill rows + docs/cli/browser.mdx mcp section (generic framing, no sightkick — not public). Embedded skills regenerated; drift green.