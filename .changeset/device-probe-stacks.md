---
"@sightmap/sightmap": patch
---

`device --probe` nests a SwiftUI screen by the app's layout stacks: an `HStack` or `VStack` that holds two or more components is an unnamed `group` (a label with the control it heads, a row of choices). The experimental `view[type=…]` node is gone, since SwiftUI's view graph names an app's views too unreliably to select on; `text` nodes now sit directly under their row.
