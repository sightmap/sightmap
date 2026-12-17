---
"@sightmap/sightmap": patch
---

`browser navigate` no longer waits forever for a page's load event. It waits at most 30 s (`--timeout-ms N` to change). A page whose document never arrives, or is still being parsed, is an error. A page that has been parsed but whose load event is late (an image from a slow host, say) is used as it is, with a note on stderr. `browser start --url` and the other commands that load a page get the same 30 s bound.
