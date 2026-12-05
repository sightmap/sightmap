---
id: sightmap-5518
title: '''Root-container Chrome: no --no-sandbox/flags passthrough, and Chrome stderr'
status: shorn
type: bug
priority: 1
created: '2026-07-26T02:16:33Z'
tags:
- browser
- containers
- dx
source: https://github.com/sightmap/sightmap/issues/45
---

Validated in go/cmd/sightmap/cmd_browser_start.go: chromeArgs is hard-coded with no way to add flags (no --chrome-flag / env var), and exec.Command's Stderr is left nil so Chrome's stderr is discarded. Running as root in a container (the standard agent env) Chrome dies with 'Running as root without --no-sandbox is not supported', but the daemon surfaces only 'chrome did not become ready: timed out waiting for CDP at 127.0.0.1:7892' — diagnosis required reading source. Fix: (a) allow extra Chrome flags via a repeatable flag and/or env var (auto-add --no-sandbox when running as root, or document it); (b) capture Chrome's stderr and include the tail in the 'did not become ready' error. Found by Chip's eval (P2-2).

#### 2026-07-26T15:37:50Z

Plane eval (Linux-root-headless container = exactly the CI target) reconfirms both parts. Adds a crash-recovery case to fold in: after a Chrome crash, a stale profile SingletonLock makes the NEXT 'browser start' die with an unrelated 'CDP timeout' (Chrome refuses the locked profile; its stderr is swallowed so the real cause is hidden — manual lock removal required). Surfacing Chrome's stderr fixes the diagnosis; also consider detecting+clearing a stale SingletonLock on start. Part 2 flags these Linux/root fixes as the top blocker for running a sightmap-driven suite in CI.

#### 2026-07-31T18:10:58Z

First-run blocker in root containers (standard agent env): Chrome won't start, no diagnostics. Bumped to p1 per new-user-impact review.