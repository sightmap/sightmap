---
"@sightmap/sightmap": minor
---

`sightmap browser expect --clipboard TEXT` waits for the clipboard to hold exactly TEXT, and `get clipboard` prints it as a JSON line, `{"text": ...}`, like `get page` (`--as NAME` keeps the text in a `run` script). The page's origin is granted the clipboard permissions (and only those) once per command, so no permission prompt blocks the read, and the tab is given focus emulation, which the Clipboard API requires. A "Copy link" or "Copy ID" button is checked by clicking it and then expecting the text, with expect's usual wait and `want …; saw …` failure, instead of stubbing `navigator.clipboard` through `eval`.
