---
id: sightmap-2eac
title: 'browser start: auto-handle headless (no $DISPLAY) and sandbox (userns clamp), with actionable launch-error hints'
status: shorn
type: bug
priority: 2
created: '2026-08-26T13:59:25Z'
parent: sightmap-d5ee
tags:
- browser
- cli
- reliability
source: https://github.com/sightmap/sightmap/issues/126
---

Surfaced on a headless linux-arm64 host: a clean `start` failed twice before
succeeding, each with a clear log message. The incantation that worked:
`nohup sightmap browser start --headless --chrome-flag=--no-sandbox ...`.

## Two independent failure axes (verified against the launcher)
1. **Headless.** No `$DISPLAY` -> Chrome exits "Missing X server or $DISPLAY".
   `start` only goes headless when `--headless` is passed
   (runBrowserStart: `if *headlessFlag { --headless=new }`); there's no
   detection of a missing display.
   - Fix: if neither `$DISPLAY` nor `$WAYLAND_DISPLAY` is set, default to
     headless (or at minimum print "no display detected — rerun with --headless").
2. **Sandbox.** "No usable sandbox" = Chrome's zygote needs unprivileged user
   namespaces, which this distro's AppArmor profile clamps (Ubuntu 23.10+ and
   many containers do this). Today `--no-sandbox` is auto-added ONLY for euid 0
   (finalChromeArgs, cmd_browser_launch.go): `if euid == 0 { --no-sandbox }`.
   A NON-root clamped host isn't covered, so it dies until the user passes
   `--chrome-flag=--no-sandbox`.
   - Fix options: (a) detect the clamp (e.g. probe
     /proc/sys/kernel/unprivileged_userns_clone == 0, or the AppArmor
     restriction) and auto-add `--no-sandbox`; (b) SAFER — keep auto-add narrow
     but make the launch error explicitly say
     "add --chrome-flag=--no-sandbox (host restricts unprivileged user
     namespaces)". Blindly always-adding --no-sandbox is a security downgrade,
     so lean toward the actionable hint over silent auto-add.

Note: neither axis is arch-specific; arm64 was incidental. The two are
orthogonal (a box can need one, both, or neither). Errors already surface via
boundedBuffer.tailReport — this yak is about auto-handling + a sightmap-authored
hint, not visibility.

Until this lands, the skill should tell agents on a headless/sandboxed host to
use `--headless --chrome-flag=--no-sandbox` (captured in 6689).

#### 2026-08-26T15:09:22Z

Implemented in PR #277 (https://github.com/sightmap/sightmap/pull/277), stacked on #276, part of #126. Headless auto-detect (Linux no-display) + sandbox hint on launch failure (safer than silent --no-sandbox). Unit-tested; Linux-only paths not live-verified on the macOS dev box. Awaiting review.