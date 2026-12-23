---
"@sightmap/sightmap": minor
---

`browser mcp call` calls a native tool from the browser's side, through Chrome's WebMCP DevTools domain, the way a built-in agent does. A tool that loads a new same-origin page now answers with that page's JSON-LD (and the call notes the page it loaded) instead of failing with a destroyed page context; a cross-origin load is reported as an error. Tools of a polyfilled `document.modelContext` are still called from the page. The library gains `browser.WebMCPTools` and `browser.WebMCPInvoke`. `browser start` also turns on Chrome's experimental `WebMCPContinuations`, so a tool can hand its call to the next page with a continuation token where the caller supports it.
