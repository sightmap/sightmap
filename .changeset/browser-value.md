---
"@sightmap/sightmap": minor
---

`sightmap browser get` and `expect` read a form control's live value as the built-in `value`: `get NameField --props value`, `expect NameField --prop value=Ada`. It covers inputs, textareas, selects and contenteditable regions, reports what the user typed rather than the markup's initial attribute, and an emptied field reads as empty (`--prop value=`). A component that wraps a control reads the first control inside it; a control under `privacy: block` or `mask` reads nothing. A corpus property named `value` still wins, as the spec reserves.
