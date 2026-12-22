---
id: sightmap-0e85
title: console list has no --json, so a caller parses a formatted line
status: hairy
type: task
priority: 3
created: '2026-12-09T05:33:56Z'
parent: sightmap-cd4b
tags:
- browser
---

Found building a gallery decomposition check for a Potemkin app (potemkin-9fd9). 'sightmap console list' prints '[N] [--] level text' lines with stack traces continuing on following lines; there is no --json. A check that must fail on any error or exception since a given index parses that format with a regex (the daemon's /devtools/console JSON is reachable only by reading .sightmap/.session for the port, as sightkick does). Wanted: console list --json (index, level, text, ts, matches) and --since INDEX.

#### 2026-12-22T21:51:03Z

*yak-tidy-2212*

Folded into [sightmap-f903](/sightmap/yaks/f9/sightmap-f903.md), which now carries the `console list --json` / `--since` ask.
