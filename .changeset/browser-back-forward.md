---
"@sightmap/sightmap": minor
---

`sightmap browser back` and `forward` step through the tab's history and settle like `navigate`: they return once the page has arrived (the requested history entry is the current one and the document is complete), for full-page entries and same-document `pushState` ones alike, so `expect --url` can follow. Two entries at the same URL are told apart, a page that redirects on arrival (an auth guard sending Back to `/login`) still arrives and the command prints where it is, and a timeout says what it waited for and where the page was. They fail, rather than wait, when there is no entry that way. Both are `run` steps, take `--settle`, and start a `--since step` window for `expect --request`. Checks of URL-replace versus push and of Back behaviour no longer need `history.back()` in an `eval`.
