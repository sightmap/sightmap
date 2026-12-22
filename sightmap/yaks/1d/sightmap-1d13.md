---
id: sightmap-1d13
title: browser start --port 0 / --cdp-port 0 auto-allocate is broken
status: shorn
type: bug
priority: 1
created: '2026-07-27T03:29:56Z'
tags:
- browser
- cli
- daemon
source: https://github.com/sightmap/sightmap/issues/448
---

Plane 0.15.5 eval Phase 5. browser start --port 0 --cdp-port 0 (docs say 0 = auto-allocate) prints '● ready port=0 cdp=1', binds server to 127.0.0.1:0, records port 1 in the session file, session unusable; status then reports an unrelated dir's session. Fix: 0 must allocate a real free port for both server and CDP, report+record the actual bound ports. Note the daemon already free-slides on default-port collision (0.15.1); this is the explicit-0 path. Validate with the binary (may not need a full browser to see the port=0/cdp=1 print).

#### 2026-09-11T15:52:50Z

*Joel Webber*

Filed upstream as sightmap/sightmap#448. Broadened scope: beyond --cdp-port/--port 0 being broken, the DEFAULT ports are the real pain. start defaults to fixed cdp=7892 / http=7891, so a second concurrent start collides with an already-running session (the .session files isolate discovery, not port allocation). Hit live while running a session review alongside another agent session already on 7892. Repro: plain start while another session holds 7891/7892 collides; --cdp-port 0 --port 0 fails with "no free port found in range 0-99". Workaround: explicit high ports + dedicated --profile (e.g. --cdp-port 8390 --port 8391 --profile ~/.sightmap/profiles/review). Bumped p2 to p1 per request. Fix: default should auto-allocate a free port, and/or 0 should actually auto-allocate.

#### 2026-09-11T15:54:46Z

*Joel Webber*

Correction after reading the source (go/browser/launcher.go, go/cmd/sightmap/cmd_browser_start.go): my earlier note was wrong about default ports colliding. FindFreePort(start) free-slides upward from start, and the default path already slides off a busy default to the next free port -- so concurrent default starts do NOT collide. The ONLY real bug is the explicit-0 path: 0 goes straight to FindFreePort(0), which scans ports 0-99 (all privileged) and fails, instead of remapping 0 to the default base as the comment and --help claim. Narrowed issue #448 to just that. Scope is smaller than first reported (defaults are fine, easy workaround) -- p1 may now be too high, left at p1 per original request pending your call.

#### 2026-12-22T21:50:24Z

*yak-tidy-2212*

Already fixed upstream: c80799d1 (#434): port 0 takes an ephemeral port (`FindFreePortExcluding`). GitHub #448 can be closed. Found in a triage of open browser yaks against v0.43.0 (code inspection).

#### 2026-12-22T21:50:25Z

*yak-tidy-2212 · kind: move · from: hairy · to: shaving · thread: ksQQra4Mqt-1RaqlOPxk4d5HZJLOAMg8P5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-12-22T21:50:26Z

*yak-tidy-2212 · kind: move · from: shaving · to: shorn · thread: ksQQra4Mqt-1RaqlOPxk4d5HZJLOAMg8P5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: shaving -> shorn

#### 2026-12-22T21:50:26Z

*yak-tidy-2212 · kind: change · section: none*

No user-facing change.