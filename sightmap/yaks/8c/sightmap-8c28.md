---
id: sightmap-8c28
title: No tree-closed way to surface a same-element state modifier as a boolean
status: hairy
type: task
priority: 3
created: '2026-09-01T22:44:45Z'
parent: sightmap-5a89
---

exists:Child only checks DESCENDANTS. A state modifier class on the element itself (e.g. .cb-alternate-date-offer__button--active on the tab button) can't be surfaced as a property, since the matched node is the button, not a descendant. Consider a self-selector/state extraction (e.g. exists on self, or attr=class + pattern like requests have).
