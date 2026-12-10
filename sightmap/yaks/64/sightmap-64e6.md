---
id: sightmap-64e6
title: device --probe is needed for a container, and a snapshot with it can take a second while the screen changes
status: hairy
type: task
priority: 3
created: '2026-12-10T00:23:38Z'
parent: sightmap-cd4b
tags:
- device
- agent-pilot
---

Found building the todo-next iOS binding (potemkin-1dfe), main@4d397623.

1. Without `start --probe` the accessibility tree is flat: an identifier set on a SwiftUI container (`.accessibilityElement(children: .contain)` + `.accessibilityIdentifier("todo.row.seed-1")`) never reaches it, so a descendant component query (`TodoItem[id=X] TodoCheckbox`, which a corpus names for web too) matches nothing. With `--probe` the same containers appear as `group[id=...]` and the query resolves. The skill says probe is optional; a binding that shares signals with the web has to require it. Wanted: say in the skill and in `status`/`snapshot` when a corpus uses descendant queries the plain tree cannot satisfy, or nest identified containers without the probe.

2. With `--probe`, `snapshot --json` normally answers in ~30 ms but took 1.0 s exactly when the app's tree changed (a list loading: 4.00 s into a 2 s-latency launch). A driver waiting on a state within 1 s (`within: 1s`) can have its one read straddle the change. sightkick now re-reads once past its budget; the underlying delay is the probe rebuilding its view graph.
