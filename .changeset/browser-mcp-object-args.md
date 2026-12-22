---
"@sightmap/sightmap": patch
---

`browser mcp call` works on current Chrome again: tool arguments go to `executeTool` as an object (Chrome now refuses the JSON string it once required; a refusal of that kind still retries with the string), and a tool object with its own `execute()`, as the WebMCP explainer now specifies, is called through it. The hint for a page with no WebMCP now names `--enable-features=WebMCP`, the switch current Chrome honours (it ignores `WebMCPTesting`).
