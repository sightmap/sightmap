---
id: sightmap-def4
title: 'match: an unmasked control''s accessible name surfaces masked text from its <label> or aria-labelledby target'
status: hairy
type: bug
priority: 3
created: '2026-11-05T17:22:11Z'
tags:
- spec
- match
---

Found while vetting sightmap/sightmap#536 (SEP-0009: a form control's accessible name under mask).

#536 vets a *masked* control's name against masked labels. But an *unmasked* control reading `dom.text` still returns its accessible name even when that name is computed from a masked `<label>` or an `aria-labelledby` target under `mask`/`block`. It is pre-existing, not introduced by #536.

SEP-0009 should say whether a name computed from masked content is withheld wherever it is read. Fix in sightmap `match` alongside `control_name.go` (added by #536, still open), with table tests.

Depends on #536 landing, since `control_name.go` is not on `main` yet.

Moved from the surveyor farm (survey-d4ae).
