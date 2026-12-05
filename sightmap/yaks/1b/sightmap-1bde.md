---
id: sightmap-1bde
title: 'Overlay renders empty: hover populates no children in #__sightmap-overlay'
status: shorn
type: task
priority: 2
created: '2026-09-21T18:34:24Z'
---

Repro (local dev CLI, burrito on :5173): #__sightmap-overlay is present, display:block, visibility:visible, z-index 2147483646, pointer-events:none — but children=0 and hovering any element renders no highlight/label. No console errors. So overlay CONTAINER injects fine but the hover->render path never populates it. Component matching itself works (click paths resolve correctly, except parameterized routes — see separate). Investigate the overlay hover/render handler; may be a dev-CLI regression. Reporter can poke live.

#### 2026-09-24T21:42:57Z

*Joel Webber*

Root cause found + fixed. content.js gated hover on state.globals.length as its corpus-loaded signal, but corpus.globals is the OPTIONAL file-root components.yaml list and is omitempty on the wire. Any view-only corpus (burrito, turbotax, sightmap init default) serves no globals key, so the gate was permanently false: onMouseMove returned before resolving anything, which is why the overlay container injected but stayed at children=0 with no console error. Clicks kept working because emitEvent gates on state.version instead - that asymmetry is what made it look like a render bug. Same gate in pollVersion also made it re-fetch the whole corpus every 4s (visible as repeated 'loaded 83 components' logs). Fix: single corpusLoaded() helper keyed on state.version, used by both paths; extension manifest bumped 0.1.19 -> 0.1.20 so ensureExtension actually reinstalls. Verified live on burrito :5173 in a separate session (server 7893 / cdp 7894): before = 0 overlay children on hover, after = 3 boxes + populated tooltip, and poll spam gone. Added Go regression guard TestContentScriptDoesNotGateOnGlobals (confirmed it fails on the pre-fix file) + changeset overlay-globals-gate. Side finding, separate issue: burrito .sightmap/.session was stale (dead pid 62074) but its recorded ports had been recycled by the live turbotax session, so browser start reported 'already running' and would have driven the turbotax Chrome - isPortAlive is not an identity check.

#### 2026-09-25T16:20:28Z

*Joel Webber*

Side finding filed separately as [sightmap-20b0](/sightmap/yaks/20/sightmap-20b0.md) (stale .session + recycled port adopts a foreign Chrome).

#### 2026-09-25T16:22:35Z

*Joel Webber*

Fix staged as PR #465 (branch fix/overlay-globals-gate): https://github.com/sightmap/sightmap/pull/465 - CI build+test green. Left in shaving pending merge.