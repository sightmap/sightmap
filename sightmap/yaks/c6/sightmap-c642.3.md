---
id: sightmap-c642.3
title: Split snapshot (observe) from capture (persist); do early to resume testing
status: shorn
type: task
priority: 1
created: '2026-07-24T21:12:33Z'
parent: sightmap-c642
---

Make snapshot a pure observe command and split capture into its OWN command (decided: fully separate, not a --capture flag). snapshot = always render annotated tree + [Coverage] to stdout (or --out FILE), never write corpus, never novelty-gate. capture = persist a novelty-gated capture into the view set; --all and the overlay Snap-view button map to capture; --force bypasses the gate. Decouple --out from set/gate.

Also evaluate folding 'iterate' into snapshot: observe largely supplants iterate's navigate+snap+coverage loop (add a coverage-only/quiet mode if needed). Prefer removing/merging over keeping both.

Update docs (cli/capture.mdx, cli/snapshots.mdx, overview), both skills (authoring 'Known limitations' para; browser skill), and regenerate the go/skills embedded copy. Land in place, before the big package moves, so browser tooling is testable again.
