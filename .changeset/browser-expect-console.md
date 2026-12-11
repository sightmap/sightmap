---
"@sightmap/sightmap": minor
---

`sightmap browser expect --console LEVEL [--console-text S] [--count N]` asserts what the page logged, with expect's usual waiting and `want …; saw …` failure (which prints the messages it found): `--console error --count 0 --since run` as the last step of a `run` script is "no console errors in this script", `--console warn --console-text deprecated --count 1` waits for a message. `error` covers `console.error` and uncaught exceptions; the levels are `error`, `warn`, `log`, `info`, `debug` and `any`. `--since` gains `run` (the start of the script) alongside `navigate`, `step` and `start`, for `--request` as well, and the console collector can now be read since a page load. A script no longer needs to hook `console` in the page with an `eval`.
