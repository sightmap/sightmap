---
id: sightmap-5e77.8
title: authoring skill command-reference inaccuracies (gap --visible, sel-probe arg
status: shorn
type: bug
priority: 3
created: '2026-08-15T17:00:00Z'
parent: sightmap-5e77
tags:
- authoring
- skill
- docs
---

Two command-reference errors in `skills/sightmap-authoring/SKILL.md` caught during
the SFDC run (both verified against the full-stack binary):

1. **`gap --visible` does not exist.** Line ~106 documents
   `sightmap gap --visible` ("`--visible` always on"), but the binary has no such
   flag — the real flag is `--include-hidden` (default off). The documented
   invocation errors: `flag provided but not defined: -visible`.
2. **`sel-probe` arg order.** The skill shows `sel-probe 'selector'` with the
   selector first, but the binary requires flags first, then `-- 'selector'`.
   A leading selector fails with "expected exactly one selector argument."

Both are pure skill-doc fixes. Cheapest to fold into the broader spec-additions
skill update (the step-3 skill work) rather than a standalone PR — note here so
we don't lose them.

Optional stretch: consider making the binary accept `--visible` as a documented
default-on no-op alias, so the ergonomic form the skill reaches for just works.

---
▸ 2026-08-16 Reparented a11e.4 → 5e77.8 (skill-doc fix belongs in the skills

herd; landed in #223 alongside the other skill changes).

---
▸ 2026-08-18T15:12:44Z

Shorn: landed in PR #223 (merged, commit 31ae338 on main). Issue #222 closed.

---
▸ 2026-08-18T15:29:08Z

Consistency fix: parent field realigned to match the ID prefix (the intended herd per the reparent logs above). Tree is derived from the parent field, which had drifted from the ID.
