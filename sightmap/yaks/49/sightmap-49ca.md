---
id: sightmap-49ca
title: '''Overlay hardening: content-derived corpus version, corpus-blind server discovery,'
status: hairy
type: bug
priority: 3
created: '2026-08-20T00:41:11Z'
tags:
- extension
- overlay
- server
---

Follow-ups split out from [sightmap-d4b5](/sightmap/yaks/d4/sightmap-d4b5.md) (the SW round-trip payload loss, now fixed by direct-fetch in content.js).

1. Server should derive /sightmap `version` from corpus CONTENT/mtime, not server start time. Today it is constant per instance, so a stale client never refetches on a change. (Defense-in-depth; the content-script now also refetches while globals==0.)
2. Extension server discovery is corpus-blind: discoverServer()/discoverDirect() probe 7891-7900 and take the first responder with no check it serves THIS corpus. A foreign daemon in range -> overlay shows another apps components. Add an identity check (site / sightmap-dir) or trust only the injected hint.
3. `browser start` can leak detached daemons on abnormal exit, filling the 7891-7900 range and pushing serverPort past the extension probe ceiling (7900). Reap on exit and/or warn when serverPort lands outside the probe window.
