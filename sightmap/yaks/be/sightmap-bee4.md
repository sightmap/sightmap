---
id: sightmap-bee4
title: browser navigate silently drives the default-port session when --sightmap-dir isn't parsed
status: hairy
type: bug
priority: 3
created: '2026-11-21T04:51:16Z'
parent: sightmap-cd4b
tags:
- plumb-pilot
---

#### 2026-11-21T04:51:17Z

*tracker-design*

Seen in the census pre-pass (potemkin-816a): two parallel arbiters, each with its own session, saw each other's page loads. Cause, reconstructed from transcripts and confirmed by repro: both wrote S="--sightmap-dir /tmp/cpp/X.corpus"; sightmap browser navigate ... $S in zsh, which passes the unsplit string as ONE argument. (1) navigate (resolveSightmapDir/resolveAddr hand-parsing in cmd_browser.go) doesn't recognise it and ignores the extra arg instead of rejecting it; (2) with the dir unresolved, browser.DefaultAddr falls back to localhost:7892 with no warning (cdpAddrForDir in cli.go warns; DefaultAddr does not). A third arbiter had started a stray session on 7892 (sightmap browser start with no corpus), so both drove that one tab. flag-parsed verbs (get, expect) correctly fail with 'flag provided but not defined'. Fix: hand-parsed verbs reject unknown args; and either warn on, or refuse, the silent default-port fallback (one rule for every verb). Repro: zsh -c "A='--sightmap-dir /path'; sightmap browser navigate URL \$A" -> drives 7892.
