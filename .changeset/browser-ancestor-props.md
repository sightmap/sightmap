---
"@sightmap/sightmap": minor
---

`sightmap browser get`, `expect` and `watch` read a property of the component *above* a match:
`--props Row.group` (and `--prop Row.group=todo`) is the `group` of the nearest enclosing `Row`.
A recorder can then sample every `Icon` once, with the row each is in, and pick the icons
under whichever row a later step binds, instead of needing that row's value before it can read.
An ancestor that isn't there, or doesn't carry the property, reads as absent. With nested
components of the same name, the field is the nearest one, while a query's own ancestor part
(`Row[group=x] Icon`) matches any enclosing one.
