---
"@sightmap/sightmap": patch
---

`sightmap browser click`, `fill` and `hover` scroll a target out from under a fixed or sticky header (or footer) before acting. A field inside the viewport but covered by such a bar counted as fully visible, was not scrolled, and the action failed with "covered by another element". The target is now also hit-tested at its center and, if something else is drawn there, scrolled to the middle of the viewport and measured again, then to each edge in turn, at most three scrolls in all. A target that no scroll uncovers (a modal, an overlay) is still reported as covered.
