---
id: sightmap-8c28
title: No tree-closed way to surface a same-element state modifier as a boolean
status: shorn
type: task
priority: 3
created: '2026-09-01T22:44:45Z'
parent: sightmap-5a89
---

exists:Child only checks DESCENDANTS. A state modifier class on the element itself (e.g. .cb-alternate-date-offer__button--active on the tab button) can't be surfaced as a property, since the matched node is the button, not a descendant. Consider a self-selector/state extraction (e.g. exists on self, or attr=class + pattern like requests have).

#### 2026-12-22T21:50:22Z

*yak-tidy-2212*

Already fixed upstream: the SEP-0017 extract object reads `{from: dom.attr, path: class, pattern: ...}` on the element itself (#483), and `dom.has` exists (#565). Found in a triage of open browser yaks against v0.43.0 (code inspection).

#### 2026-12-22T21:50:23Z

*yak-tidy-2212 · kind: move · from: hairy · to: shaving · thread: ksQQra4Mqt-1RaqlOPxk4d5HZJLOAMg8P5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-12-22T21:50:23Z

*yak-tidy-2212 · kind: move · from: shaving · to: shorn · thread: ksQQra4Mqt-1RaqlOPxk4d5HZJLOAMg8P5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: shaving -> shorn

#### 2026-12-22T21:50:23Z

*yak-tidy-2212 · kind: change · section: none*

No user-facing change.
