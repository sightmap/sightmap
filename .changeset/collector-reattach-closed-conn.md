---
"@sightmap/sightmap": patch
---

`sightmap browser`: the session's console and network log no longer silently stop recording a tab. When the collector's connection to a tab ended while the tab stayed open (machine sleep, Chrome closing the socket, a renderer swap), the tab was never attached again, so `/devtools/console` and `/devtools/network` kept answering with old entries and `dropped: 0` while nothing new arrived. The collector now notices the closed connection, logs it to stderr, and reattaches on its next tab poll, re-applying any `inject --persist` scripts. Console messages Chrome replays to the new connection are not recorded a second time, while ones logged during the gap are.
