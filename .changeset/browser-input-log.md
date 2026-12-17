---
"@sightmap/sightmap": minor
---

The session daemon keeps a log of what `--human` commands send, so a viewer can draw the pointer (a screenshot doesn't show a pointer moved through CDP). Each command posts its events as they happen, about every 100 ms:
- every pointer position;
- presses and releases;
- scroll steps;
- keystrokes, without the key.

`GET /input?since=N` on the daemon returns the events numbered from N onward (`{"next": M, "events": [...]}`). Without `--human` nothing is logged, and nothing is ever injected into the page.
