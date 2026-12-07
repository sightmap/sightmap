---
"@sightmap/sightmap": minor
---

`sightmap browser expect --request 'PATCH /api/issues/*'` asserts what the page sent: a matching request was made (waiting for it, like any `expect`), or with `--count N` / `>=N` / `<=N` exactly that many, and `--count 0 --for MS` that none was. `--body-has KEY=VALUE` checks the request body (JSON, with `a.b` paths, or a form). The window is explicit, since the collector's buffer is never cleared: `--since navigate` (the default: the tab's last page load), `step` (the last action in a `run` script) or `start`. A failure prints the requests it saw and whether the method and URL or the body fell short. `sightmap network list` takes `--method`, `--path` (with `*`) and `--since navigate` for the same read as a list. Rules such as "one write per edit" and "no request when the value did not change" no longer need an `eval` of the network log.
