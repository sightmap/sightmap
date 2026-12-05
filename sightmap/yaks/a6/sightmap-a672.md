---
id: sightmap-a672
title: 'sightmap browser: snapshot and act inside iframes, including cross-origin (OOPIF) frames'
status: shorn
type: task
priority: 2
created: '2026-11-14T02:11:58Z'
---

#### 2026-11-14T02:11:59Z

*voyager-design*

Found driving potemkin's Kite (MCP Apps host): widgets render in a cross-origin sandbox iframe (127.0.0.1:5274/sandbox) with the widget document nested in a further iframe. sightmap snapshot shows each as a leaf 'Iframe' node; nothing inside is addressable, so click/fill/wait-for can't reach widgets. --tab <iframe target> gets one level, then stops at the nested frame. Workaround used: raw-CDP helper (/tmp/run/w.mjs in potemkin work) that finds iframe targets, reads the inner doc, sums offsets, dispatches Input.dispatchMouseEvent on the top page — fragile (scroll timing, offset bugs). Current code: go/browser attaches to the page target only; DOM.getDocument pierce:true but no Target.setAutoAttach/flattened sessions for OOPIFs; probe.js doesn't descend into same-origin contentDocument; probe.js comments reference an 'embedFrames' step that doesn't exist. Need: (1) snapshot descends into child frames (same-origin via contentDocument, cross-origin via per-target CDP sessions), embedding subtrees at their offsets; (2) component IDs are frame-qualified so click/fill/hover/wait-for/bounds act in the right frame; (3) views/components match per frame (a widget's corpus entries match inside its sandbox). This is how every MCP Apps host renders widgets. Work happens as a PR in the public sightmap repo (no yaks there).

#### 2026-11-14T02:11:59Z

*voyager-design · kind: move · from: hairy · to: shaving · thread: ksQQHiRelO5QRkC1fvHa0bKeApLOAFtemZIBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-11-14T05:15:08Z

*voyager-design*

Draft PR https://github.com/sightmap/sightmap/pull/552 (branch iframes-oopif, ec2f314), CI green. Built from the branch with go install into ~/go/bin. Live in the potemkin herd browser: snapshot shows Kite's nested widgets with Voyager component names (TripPanel 2_13 under two Iframe levels), click 2_34 (EditDatesButton) → TripBar editing=true, click 2_39 (Cancel) → false. Frames report 'no view matched' for the /sandbox URL, as expected: corpus needs a view for the sandbox, and the PR proposes an SEP for frame-content predicates since every widget loads at /sandbox. Left: review + merge (Joel), drag scroll-into-view.

#### 2026-11-16T17:48:18Z

*voyager-design*

Landed in sightmap #552 (e8ca559 on main): snapshots and interactions inside same-origin, cross-origin (OOPIF) and nested iframes.

#### 2026-11-16T17:48:19Z

*voyager-design · kind: move · from: shaving · to: shorn · thread: ksQQHiRelO5QRkC1fvHa0bKeApLOAFtemZIBxBCA0aLJyrhJPreUvVwLftHG*

moved: shaving -> shorn
