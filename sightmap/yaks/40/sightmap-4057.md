---
id: sightmap-4057
title: '`browser mcp list` should show parameters'
status: shaving
type: bug
priority: 3
created: '2026-12-23T14:54:26Z'
tags:
- webmcp
---

Calling `mcp list` gives tool names and descriptions, but no parameters.
`mcp list --json` gives the full schema, but that's unnecessarily verbose for most cases.

```
> sightmap browser mcp list

WebMCP (native) — 2 tool(s):
  find_issues — Search Tack issues by text (title words, or an identifier such as WEB-142). Returns up to 20 matches as JSON, each with its identifier and title. Use an identifier with open_issue.
  open_issue — Open an issue's page in Tack, by its identifier (such as WEB-142), so the user sees it.
(use --json for full input schemas; call one with 'browser mcp call <tool> --args {…}')
```

It would be nice if you got something more like:
```
...
  find_issues - [description]
    query: string - [param desc]
    limit?: number - [param desc]
...
```

#### 2026-12-23T14:55:39Z

*Joel Webber*

Also worth noting: We should decide whether `--args [json]` or `--param "prop=val" ...` is the best advice to give in the hint and/or skill guidance.

#### 2026-12-23T15:10:59Z

*yak-tidy-2212 · kind: move · from: hairy · to: shaving · thread: ksQQra4Mqt-1RaqlOPxk4d5HZJLOAMg8P5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving
