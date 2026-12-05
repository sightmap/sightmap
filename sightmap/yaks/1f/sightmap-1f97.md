---
id: sightmap-1f97
title: Component queries can't filter on Child.prop / exists-derived properties
status: dead
type: bug
priority: 3
created: '2026-09-01T22:44:45Z'
parent: sightmap-5a89
---

bounds/click component queries only resolve DIRECT extracts (extract: text / attr=). A discriminator computed via Child.prop (e.g. FareOption[cabin] where cabin=Cabin.text) or exists: does NOT resolve, even though snapshot DISPLAYS it. On jetblue SelectFlights, FareOption[label*=Mint] (direct text) works but FareOption[cabin=Main] (Child.prop) matches nothing. Forces authors to duplicate a direct discriminator alongside the structured field. Either make the query engine honor computed props, or document/lint that selection discriminators must be direct.

#### 2026-09-01T23:15:46Z

WITHDRAWN/incorrect. Verified queries DO filter on Child.prop-derived values: TripTypeSelector[value*='Round trip'] (value=TripButton.text) resolves in bounds and returns a box. My earlier 'no match' tests were on EMPTY props (cabin/flight_no extract empty from role-less spans) and a wrong operator (flight_no ^= 'B6' but flight_no=' B6 123' has a leading space). Real root cause is [sightmap-a3c7](/sightmap/yaks/a3/sightmap-a3c7.md). Slaughtering.