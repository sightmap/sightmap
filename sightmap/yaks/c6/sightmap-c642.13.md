---
id: sightmap-c642.13
title: 'Retire --launch / browser launch / external-Chrome: single daemon-owned session'
status: shorn
type: task
priority: 2
created: '2026-07-25T22:13:52Z'
parent: sightmap-c642
---

Prerequisite spun out of .12's design: the browser start daemon OWNS the Chrome session (and all its tabs); the collector lives there. Retire every externally-/self-launched Chrome path so no tool can run against a Chrome with no daemon/collector.
- Remove --launch from liveFlags (cli.go connect -> browser.Connect) and sel-probe (--launch/doLaunch).
- Remove browser.ConnectOrLaunch (revert .10a addition); callers use browser.Connect.
- Remove 'browser launch' subcommand (runLaunch) + dispatch + usage line; remove now-dead freePort().
- Remove browser.Launch + LaunchOptions from launcher.go; remove TestLaunch (flaky integration test) + orphaned pollCDPReady.
- Keep: SessionInfo/Read/Write/Remove, FindFreePort(Excluding), FindChrome, DefaultAddr (reads session port), isPortAlive. browser start uses exec.Command directly.
- Update help/usage; Connect already emits 'Start a session first: sightmap browser start'.

#### 2026-07-25T22:17:49Z

PR opened as #25 (branch refactor/retire-launch). Removed --launch (liveFlags+sel-probe), ConnectOrLaunch, browser.Launch/LaunchOptions, browser launch subcommand (runLaunch), freePort, flaky TestLaunch. -361 lines. Green locally, smoke-tested vs burrito session.