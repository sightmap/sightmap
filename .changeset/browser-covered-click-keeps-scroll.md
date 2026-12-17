---
"@sightmap/sightmap": patch
---

When `sightmap browser click`, `fill` or `hover` cannot uncover a target that was fully visible (a full-page overlay or modal is over it), it now puts the window and the scrolling ancestors back where they were before reporting "covered by another element", instead of leaving the page at the last scroll it tried.
