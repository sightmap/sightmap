---
"@sightmap/sightmap": patch
---

`extract: { from: dom.attr, path: id }` (and `path: class`) now reads the element's id and classes the way an attribute selector does, so it resolves on trees that keep the id only as the element's id, such as `sightmap device` snapshots and native trees from other consumers. Before, a component selected by `[id^="menu.tab."]` extracted nothing from its own id.
