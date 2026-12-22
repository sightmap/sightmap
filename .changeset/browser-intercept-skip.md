---
"@sightmap/sightmap": minor
---

`sightmap browser intercept add REQUEST --skip N` lets the first N matching requests through untouched and then applies the rule, with `--times M` to the following M: `--skip 1 --times 1` fails only the second call, for an action and its undo that are the same request. A skipped request is handled as if the rule did not name it (an older rule for the same request can still take it) and is not a hit. `intercept list` shows `skip 1 (0 left)` beside the times count, and a negative `--skip` is refused.
