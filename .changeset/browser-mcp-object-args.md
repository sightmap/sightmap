---
"@sightmap/sightmap": minor
---

WebMCP works in `sightmap browser` out of the box. `browser start` launches Chrome with native WebMCP on (`--enable-features=WebMCP`; Google Chrome ships it off behind a flag), so a page's `document.modelContext` tools are there for `browser mcp` and in-browser agents; `--chrome-flag=--disable-features=WebMCP` turns it off. A `--chrome-flag=--enable-features=…` or `--disable-features=…` of your own now adds to the lists `browser start` passes instead of replacing them (Chrome keeps only the last of each). `browser mcp call` works on current Chrome again: tool arguments take the shape the surface asks for: an object where `inputSchema` is an object (Chrome 159, polyfills), a JSON string where it is a string (earlier Chrome), and a tool object with its own `execute()`, as the WebMCP explainer now specifies, is called through it.
