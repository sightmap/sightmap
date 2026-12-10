---
id: sightmap-40b3
title: device reports a text field's placeholder as its value while empty
status: hairy
type: task
priority: 3
created: '2026-12-10T00:23:49Z'
parent: sightmap-cd4b
tags:
- device
- agent-pilot
---

Found building the todo-next iOS binding (potemkin-1dfe), main@4d397623.

A SwiftUI `TextField("What needs doing?", text: $t)` that is empty reports `value="What needs doing?"` (UIKit gives the placeholder as the accessibility value). A corpus property `value` that must be `""` when empty (web: `data-value`) cannot tell empty from "holds the placeholder text". `fill`'s own answer knows the difference (`placeholder` in its result) but a snapshot does not. The app had to draw the placeholder itself, as an overlay, and give the field an empty prompt.

Wanted: when a text field shows its placeholder, `device` reports `value` absent and exposes the placeholder as its own attribute, so a corpus reads `placeholder` and `value` as on the web.
