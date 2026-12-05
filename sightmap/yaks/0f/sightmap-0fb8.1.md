---
id: sightmap-0fb8.1
title: '''Visibility-model alignment: coverage/renderer disagree on opacity:0 / off-canvas'
status: shorn
type: bug
priority: 2
created: '2026-07-26T17:37:22Z'
parent: sightmap-0fb8
tags:
- loudness
- coverage
- snapshot
- visibility
source: https://github.com/sightmap/sightmap/issues/40
  / pointer-events:none nodes'
---

Split from [sightmap-e1b4](/sightmap/yaks/e1/sightmap-e1b4.md) (part 1). Coverage's VisibleOnly gate and the tree renderer (render.decide) disagree about what counts as visible for nodes that are opacity:0, translated off-canvas (translateX -100%), pointer-events:none, or off-viewport (InViewport=false). probe.js sets IsVisible without accounting for opacity/pointer-events/off-canvas, so e.g. Plane's off-canvas sidebar peek and pre-rendered context-menu portals are counted as visible interactive orphans by coverage while being effectively invisible. The tree renderer and the coverage counter must agree on visibility. Needs probe.js/extract changes and live validation against Plane's off-canvas sidebar (the D7 repro). Split off from the exit-code/empty-page work (e1b4) which shipped separately.

#### 2026-07-27T03:31:14Z

Plane 0.15.5 eval confirms the D7 repro directly: 260 of the issues page's 663 'visible' interactive nodes are CLOSED context menus in #context-menu-portal; one catch-all container converted 39% of the page to 'covered' with no semantic value. Also flags the philosophical problem: the 0-orphan metric rewards container-wrapping (metric gaming the docs warn against).

#### 2026-07-27T20:20:31Z

Shipped as PR #80 (branch visibility-alignment). Added comps.PropagateInvisibility (post-extraction pass folding ancestor visibility into IsVisible), applied in extract.BuildTree (live) + matchCapture (offline). Renderer now drops invisible subtrees regardless of interactivity, so renderer+coverage read one effective-visibility signal. Validated on captured Plane corpora: issues-list 663->339 interactive (the '260 closed-menu' D7 repro), work-item 220->151, home 150->92. --include-hidden still counts all. Rejected the negative-bounds off-canvas heuristic (only caught content scrolled a few px above fold = legit actionable). Tests added; full go checks clean. Live extraction path confirmed (login-page snapshot). Awaiting merge.

#### 2026-07-27T20:58:57Z

REWORKED per PR review: dropped the Go-side PropagateInvisibility approach in favor of computing effective visibility in-browser. probe.js computeVisibility now uses Element.checkVisibility (opacity/visibility/display/content-visibility, ancestor-aware) + zero-size guard + per-element fallback. Renderer still drops invisible subtrees regardless of interactivity. Confirmed the real mechanism from Plane source: closed context menus are opacity:0 full-screen overlays (items keep own opacity:1), which checkVisibility handles natively. Validated live (creds fixed: pw is 2P3l5a8n!! double-bang): WorkspaceHome same session 106->37 visible interactive as phantom overlay nodes dropped; synthetic eval confirmed checkVisibility=false for button under opacity:0 wrapper. PR #80 force-updated to single clean commit; issue #40 note added. Awaiting merge.