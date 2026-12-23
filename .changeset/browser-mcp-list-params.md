---
"@sightmap/sightmap": patch
---

`browser mcp list` shows each tool's parameters under it, one line each (`query: string — description`, `limit?: number` when optional; enums, arrays and type unions in short form), so a call can be written without `--json`. Its hint, the docs and the `sightmap-browser` skill now lead with `mcp call <tool> --param name=value`, keeping `--args '{…}'` for nested values.
