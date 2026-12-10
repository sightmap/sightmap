---
id: sightmap-51f6
title: 'device ignores SEP-0014 environments: views are inferred, app_id is never compared, one view name per platform draws a warning'
status: hairy
type: task
priority: 3
created: '2026-12-10T00:23:50Z'
parent: sightmap-cd4b
tags:
- device
- agent-pilot
---

Found building the iOS binding (potemkin-1dfe).

`environments:` (SEP-0014) declares `platform: ios`, `app_id`, `backend`, and views take `environments: [..]`. `sightmap device` ignores both: it infers the view with the most matching components, and never compares the session's bundle id with `app_id`. So a corpus with a web view and an iOS view of the same components works only because each platform's selectors match nothing on the other, not because the view is chosen by environment.

Two consequences met:
- One view name per environment is the natural spelling (`TodoList`, a selector set per platform) but two views with one name draw `view name "TodoList" is defined 2 times; view names should be unique`, so the iOS view is `TodoScreen`.
- A property's `extract` is one object, so `TodoItem.id` (`data-id` on web, the tail of an identifier on iOS) cannot be one definition. A component is defined twice, once per view, and keeping the names and properties in step is a convention.
- A consumer that reads every view (a gallery check over the corpus's components) sees the other platform's components, and has to filter by environment itself.

Wanted: device and browser select a view by the session's environment (`app_id` for native); allow one view name per environment; either allow per-platform `extract` alternatives or say that two views sharing a vocabulary is the intended shape.
