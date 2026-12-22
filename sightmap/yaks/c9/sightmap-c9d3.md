---
id: sightmap-c9d3
title: Extension click-paths don't resolve on parameterized routes (/items/:id)
status: shorn
type: task
priority: 2
created: '2026-09-21T18:34:31Z'
---

On /items/:id the extension emits bare 'click' events with no component path, while /, /cart, /checkout, /confirmation resolve correct paths. Root cause: live path-generation doesn't resolve URL placeholders / parameterized routes (route: /items/:id). NOTE: the offline CLI matcher DOES resolve :id (jev item-detail view activates via a concrete /items/x URL), so this is specific to the extension's live route matching. To be addressed by SEP-0008 (URL placeholders). Link when SEP-0008 lands.

#### 2026-12-22T21:53:12Z

*yak-tidy-2212*

Triage against v0.43.0 says likely fixed by code inspection (59ee: `status`, `console`, `network` all take `--sightmap-dir`; c9d3: the extension resolver matches `:param`, #510). Rerun the repro, then shear.

#### 2026-12-22T22:18:23Z

*yak-tidy-2212*

Shearing as fixed (Joel: shear what looks fixed and regrow if it recurs). #510 (43a63ded) made the overlay select views the way the CLI does; its route matcher previously knew only `*` and `**`, so `:param` routes never resolved. Not reproduced live.

#### 2026-12-22T22:18:24Z

*yak-tidy-2212 · kind: move · from: hairy · to: shaving · thread: ksQQra4Mqt-1RaqlOPxk4d5HZJLOAMg8P5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-12-22T22:18:25Z

*yak-tidy-2212 · kind: move · from: shaving · to: shorn · thread: ksQQra4Mqt-1RaqlOPxk4d5HZJLOAMg8P5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: shaving -> shorn

#### 2026-12-22T22:18:25Z

*yak-tidy-2212 · kind: change · section: none*

No user-facing change.
