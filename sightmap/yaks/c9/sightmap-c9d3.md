---
id: sightmap-c9d3
title: Extension click-paths don't resolve on parameterized routes (/items/:id)
status: hairy
type: task
priority: 2
created: '2026-09-21T18:34:31Z'
---

On /items/:id the extension emits bare 'click' events with no component path, while /, /cart, /checkout, /confirmation resolve correct paths. Root cause: live path-generation doesn't resolve URL placeholders / parameterized routes (route: /items/:id). NOTE: the offline CLI matcher DOES resolve :id (jev item-detail view activates via a concrete /items/x URL), so this is specific to the extension's live route matching. To be addressed by SEP-0008 (URL placeholders). Link when SEP-0008 lands.
