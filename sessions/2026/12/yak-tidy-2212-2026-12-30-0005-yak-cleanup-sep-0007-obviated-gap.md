---
type: session-review
title: 'Yak cleanup: SEP-0007 obviated, gap families triaged, browser mcp list'
source: session-note
actor: yak-tidy-2212
person: Joel Webber
host: joel
harness: delta
thread: ksQQra4Mqt-1RaqlOPxk4d5HZJLOAMg8P5IBxBCA0aLJyrhJPreUvVwLftHG
day: 2026-12-30
written: '2026-12-30T00:05:00Z'
good: 1
---

## Summary

The sightmap part of a long cross-farm session; the full record (turns, lessons) is the session note in the sightkick farm: sessions/2026/12/yak-tidy-2212-2026-12-30-0002-yak-cleanup-webmcp-across-loads-and.md.

- The SEP-0007 signals family (sightmap-ba02) is obviated by sightkick's signals and closed dead. Signals stay out of sightmap, a cleaner base for downstream consumers.
- The two agent-run gap families (sightmap-cd4b, sightmap-5a89) triaged: fixed items shorn, duplicates and obviated items closed, the rest kept as small yaks.
- `browser run` stays out of the signals business: step-level checks belong to sightkick procedures; sightmap keeps the primitives.
- Landed: #637-#639 (native WebMCP by default, `mcp call` on Chrome 159, `browser mcp list` shows parameters) and SEP-0012 (#405).

## Turns

- good: clean up the sightmap families, decide where `browser run` settles (graded in the main note)

## Saved

- 55 yaks touched over the session: 15 shorn, 17 dead, 8 created, the rest noted; families sightmap-ba02, sightmap-cd4b, sightmap-5a89, and sightmap-4057.
- Code: sightmap/sightmap#637, #638, #639, #405.

## Lessons

- See the main note; nothing specific to this farm.
