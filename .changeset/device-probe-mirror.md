---
"@sightmap/sightmap": patch
---

`sightmap device --probe` no longer crashes apps that use SwiftData `@Query` inside a `NavigationStack` or `TabView`: the probe reads SwiftUI's view graph with `Mirror` instead of SwiftUI's JSON encoder, which trapped on those screens. Snapshots are unchanged. Building the probe now also needs the Swift compiler, which Xcode includes.
