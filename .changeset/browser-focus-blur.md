---
"@sightmap/sightmap": minor
---

`sightmap browser focus (COMPONENT-ID | 'ComponentQuery')` gives an element keyboard focus without a click or a key press, in whichever frame holds it (it fails with `TARGET could not take focus` when focus did not land, as on a disabled control), and `sightmap browser blur ['ComponentQuery']` takes it off: with a target, only if that element is the focused element of its document (otherwise it does nothing, says so and exits 0); with no target, whatever element of the top document is focused. Both take `--settle` and are `run` steps. With `expect --focused`, a check can say that focus returns to where it was.
