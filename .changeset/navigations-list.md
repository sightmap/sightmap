---
"@sightmap/sightmap": minor
---

`sightmap navigations list` shows how each browser tab got to each page: the URL, the time, and whether it was `loaded` (a link, a typed URL, a form, `browser navigate`), `reloaded`, `pushed` (`pushState`, a `#fragment` change), `replaced` (`replaceState`, `location.replace`) or `traversed` (back, forward). The session keeps the log across page loads, so it holds every navigation since it began, and `--after SEQ` reads what came since the last entry you saw without skipping any. `--json` gives the entries for a script to read, each with `sameDocument`: `true` when the navigation stayed in the tab's current document (`pushState`, `replaceState`, a fragment change, a back or forward between entries of one document) and `false` when it created a new one (a load, a reload, a back or forward that brings up another document).
