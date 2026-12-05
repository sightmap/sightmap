---
id: sightmap-4d6c
title: 'Snapshot fidelity: open dropdowns / portal overlays never appear in any snapshot'
status: hairy
type: bug
priority: 2
created: '2026-07-26T15:37:02Z'
tags:
- observe
- snapshot
- portals
source: https://github.com/sightmap/sightmap/issues/42
---

The #1 practical bottleneck on dropdown-heavy apps (Plane eval Phase 4): an OPEN priority dropdown / context menu renders in a portal that never appears in ANY snapshot, even with --include-hidden. Both A/B arms (with and without the map) hit the same wall and fell back to reading option coordinates via eval + raw 'click --x --y' — the one interaction that can't be named or healed. Naming/vocabulary can't help where the observation layer is blind. The authoring loop (coverage over captured pages) also never prompts the curator to discover open-dropdown states, so the workaround can't even be banked as memory easily. This is also macro-prerequisite #1 (a macro recorded through a portal bakes in an unhealable coordinate step). Investigate capturing portal/overlay content in the observe layer (portals render at document root, often position:fixed/absolute with high z-index; the a11y walk may skip them). Origin: Plane eval Phase 4 + Part 2 macros assessment.

#### 2026-07-26T16:16:45Z

Reclassified feature -> BUG per Joel. Distinguish two cases: (a) NATIVE <select> popups are OS-rendered, not in the DOM/CDP — genuinely unobservable, out of scope, document as a known limitation; (b) CUSTOM/PORTAL dropdowns (Plane's case — it's a React app; the eval names #context-menu-portal) render into the DOM at document root, so their content IS reachable and SHOULD appear in the snapshot — its absence is a bug. The snapshot already combines a cdp-probe.js DOM walk AND Accessibility.getFullAXTree (browser.ExtractComponents), both of which reach document-root portals. Root-cause candidates to check live against Plane: (1) the probe walk root / --include-hidden visibility filter dropping opacity:0/pointer-events:none/transform-offscreen portal nodes; (2) getFullAXTree returning the menu but marked 'ignored' (aria-hidden) and the merge dropping it; (3) a snapshot-triggered focus/blur race that CLOSES the menu before the CDP calls run (menus that dismiss on outside-click). Needs live investigation on the running Plane instance to pinpoint which. Scope the fix to DOM-present overlays; call out native-select as unfixable.

#### 2026-07-31T21:46:48Z

Related observe side-effect (Plane eval): taking a snapshot CLOSES an open popover/dropdown (focus/blur), so transient UI is destroyed by the act of observing — both A/B state-task runs mis-concluded their click failed. Same user-visible space as #42 (open overlays not visible); fold here rather than a separate issue.