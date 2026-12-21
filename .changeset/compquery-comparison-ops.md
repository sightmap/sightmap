---
"@sightmap/sightmap": minor
---

Component queries take `!=` and the orderings `>=`, `<=`, `>`, `<`: `Row[state_type!=canceled]`, `Row[count>=2]`, `Row[due<2026-01-01]`, each with the optional ` i` flag. An ordering compares as numbers when the property and the operand both parse as numbers (two integers compare exactly, even above 2^53), and as strings otherwise (so ISO dates order correctly); a component without the property never satisfies one. `!=` reads a missing property as empty, because sightmap omits a property whose value is empty: `[note!=""]` means "has a non-empty note". `=`, `^=` and `*=` are unchanged.
