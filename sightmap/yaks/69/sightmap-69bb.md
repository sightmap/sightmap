---
id: sightmap-69bb
title: device launch/relaunch cannot pass launch arguments or environment, and nothing resets app state
status: hairy
type: task
priority: 3
created: '2026-12-09T22:58:42Z'
parent: sightmap-cd4b
tags:
- device
- agent-pilot
---

Found building a device backend for sightkick signals (potemkin-1dfe / sightkick-084c), at main@4d397623.

A check has to start the app from known data and with a fault armed ("fixture=empty", "fail=/api/todos", "latency=2000"). On the web that is a URL; on device it is a launch argument or environment variable. `sightmap device launch|relaunch` accept neither (`relaunch -x` is "flag provided but not defined"); Simctl.Launch has an Env field but only the network layer and probe fill it (session.launchEnv).

Workaround used: `xcrun simctl spawn UDID defaults write BUNDLE key value` before `relaunch`, with the app reading the key from UserDefaults. It works (the app logged the value after relaunch) but it persists across relaunch and reinstall, goes around the tool, and a backend must remember to clear it.

Also no reset: `start --app` over a running session reinstalls but keeps the data container (UserDefaults survived). There is no `device reset` / uninstall / clear-data, so "start from nothing" is a hand-run `simctl uninstall` (which the session then loses).

Wanted: `device relaunch [--arg X ...] [--env K=V ...] [--fresh]` (fresh = erase the app container first), remembered by the session so `launch` repeats them, and shown in `status`.
