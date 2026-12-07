---
"@sightmap/sightmap": minor
---

`sightmap browser storage get KEY [--session]` prints a web storage value (no KEY lists the keys), and `expect --storage KEY=VALUE` / `--storage-absent KEY` wait for it, with `--session` for `sessionStorage`. A stored JSON value is read into with `KEY.path` (`--storage prefs.sort.order=desc`); a key that contains dots is tried whole before it is split. A failure says what the storage held instead. `storage` is a `run` step (with `--as`), and `browser eval` of `localStorage`/`sessionStorage` hints at the verb. Checks of saved drafts, persisted options and remembered choices no longer need an `eval`.
