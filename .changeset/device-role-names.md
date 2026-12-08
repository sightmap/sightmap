---
"@sightmap/sightmap": minor
---

`sightmap device` names roles the way other readers of native trees do: `tablist` (was `tabbar`), `navigation` (was `navbar`), `img` (was `image`), and `textbox` for every text input (was `textfield`, `securetextfield`, `searchfield` or `textview`). Update selectors that name these roles; selectors by id are unaffected. A password field's text still stays out of the run log.
