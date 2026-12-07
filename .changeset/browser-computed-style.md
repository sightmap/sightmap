---
"@sightmap/sightmap": minor
---

`sightmap browser get` and `expect` read an element's computed style by query: `get Row --props style:color,style:font-weight`, `expect Fade --prop style:opacity=0.5`, `expect Danger --prop style:color=red`. Values compare by meaning rather than spelling: colours written as a name, `#hex`, `rgb()` or `hsl()` (space or comma syntax, with alpha) are one colour whatever the page reports, `bold` is `700`, `0.50` is `0.5`, and a pixel length reads as a number for `>=`, `<` and `=N~T`. `style:--name` reads a custom property, and a camelCase `style:fontWeight` is accepted. Colours outside sRGB compare as text. `browser eval` of `getComputedStyle` now hints at the verb.
