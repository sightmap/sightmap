---
"@sightmap/sightmap": patch
---

`sightmap browser hover` reaches its target the way `click` does: it scrolls the element into view and hit-tests it before moving the pointer, so a hover-only control on a card below the fold shows (before, the pointer went to the card's off-screen center, the page saw nothing, and the command still printed `hovered`), and a target behind an overlay is an error. `click` and `hover` also wait, up to 2 s, for the target to stop moving (no finite CSS transition or animation running on it or an ancestor, and the same box on two reads) before measuring it, so a close button in a drawer that is still sliding in is clicked where it comes to rest instead of failing with "could not be scrolled into the viewport". `visible` is unchanged: it still reads true for an element a transform has pushed off screen.
