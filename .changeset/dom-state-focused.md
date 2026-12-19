---
"@sightmap/sightmap": minor
---

`from: dom.state` accepts a fifth name, `focused`: `"true"` on the node that is its document's (or shadow root's) active element, `"false"` on any other node that can take focus (a natively focusable element, one with a `tabindex` attribute, or a `contenteditable` host), and absent elsewhere. A property such as `extract: { from: dom.state, path: focused }` lets a query or an `expect` say where focus is, and where it returns to. Under `mask` it resolves like the other state names; an attribute called `focused` is still withheld. This extends the closed set of four in SEP-0013, so it ships with the draft SEP-0028. The iOS device helper and the browser extension do not carry it yet.
