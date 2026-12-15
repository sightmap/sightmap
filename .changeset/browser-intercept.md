---
"@sightmap/sightmap": minor
---

`sightmap browser intercept` lets a test driver cause network faults and latency for requests the corpus names, on any web app, with no hook in the app. `intercept add AddTodo --status 500` answers a request with an error, `--delay MS` holds it before the real request goes through, `--abort` fails it at the network level, `--body`/`--body-file` stubs the answer, and `--times N` limits a rule to the next N matches. `intercept list` and `intercept clear [ID]` complete the set, and all three work as `browser run` steps. Rules last for the session, across navigation and new tabs. The network log keeps an intercepted request with the status the page saw and marks it `intercepted`.
