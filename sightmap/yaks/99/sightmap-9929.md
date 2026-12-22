---
id: sightmap-9929
title: Show keyboard focus in snapshots (or a 'browser focus' query)
status: shorn
type: feature
priority: 3
created: '2026-11-16T21:48:51Z'
parent: sightmap-cd4b
tags:
- browser
- agent-pilot
---

Keyboard journeys (J2 Tab order to the Priority pill, J8 focus stays on WEB-120 after Esc, J6 reply box focused) needed repeated browser eval of document.activeElement and closest([data-component]). The snapshot doesn't mark the focused node. Want a focused=true marker on the focused component (and the nearest named ancestor when the focused element itself is unnamed), or 'browser focus' printing the component path. Related but different: [sightmap-662e](/sightmap/yaks/66/sightmap-662e.md) (checkFocused).

#### 2026-12-22T21:50:20Z

*yak-tidy-2212*

Already fixed upstream: `get` reports `focused` and `get page` reports `focus`; `expect --focused` (#560), `focus`/`blur` (#633), `dom.state: focused` (#634). Found in a triage of open browser yaks against v0.43.0 (code inspection).

#### 2026-12-22T21:50:21Z

*yak-tidy-2212 · kind: move · from: hairy · to: shaving · thread: ksQQra4Mqt-1RaqlOPxk4d5HZJLOAMg8P5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-12-22T21:50:21Z

*yak-tidy-2212 · kind: move · from: shaving · to: shorn · thread: ksQQra4Mqt-1RaqlOPxk4d5HZJLOAMg8P5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: shaving -> shorn

#### 2026-12-22T21:50:21Z

*yak-tidy-2212 · kind: change · section: none*

No user-facing change.
