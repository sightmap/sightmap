---
"@sightmap/sightmap": minor
---

`sightmap browser drag SOURCE ... --hold` stops at the drop point with the pointer button still down, and `drag --release` drops it there, so state that exists only during a drag (a hint, a highlighted column, a drop line) can be checked with `expect`, `get` or `screenshot` between the two, as separate commands or as steps of a `run` script. The held button outlives the command that pressed it; a second `--hold` is refused while one is held; a held drag ends when the page reloads and cannot be held in a frame of another process. Checks no longer need to background a `drag` and race an `eval` against it.
