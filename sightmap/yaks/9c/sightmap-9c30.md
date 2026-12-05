---
id: sightmap-9c30
title: browser screenshot silently ignores a positional path
status: hairy
type: bug
priority: 3
created: '2026-11-16T21:48:56Z'
parent: sightmap-cd4b
tags:
- browser
- agent-pilot
---

'browser screenshot /tmp/x.png' wrote ./screenshot.png in the cwd (the worktree) and ignored the argument; the path flag is --out. Accept a positional path, or error on unexpected arguments. Writing into the cwd also risks committing screenshots.
