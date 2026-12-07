---
"@sightmap/sightmap": minor
---

`sightmap browser back` and `forward` step through the tab's history and settle like `navigate`: they return once the page has arrived (the URL is the entry's and the document complete), for full-page entries and same-document `pushState` ones alike, so `expect --url` can follow. They fail, rather than wait, when there is no entry that way. Both are `run` steps, take `--settle`, and start a `--since step` window for `expect --request`. Checks of URL-replace versus push and of Back behaviour no longer need `history.back()` in an `eval`.
