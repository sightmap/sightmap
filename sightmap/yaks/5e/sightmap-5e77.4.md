---
id: sightmap-5e77.4
title: authoring skill — wire runtime-entity authoring into the phase loop + done-checklist
status: shorn
type: feature
priority: 2
created: '2026-08-15T18:30:00Z'
parent: sightmap-5e77
tags:
- authoring
- skill
---

The 2026-08-15 re-test (fresh sub-agent, updated skills, SFDC-from-4-comp-starter)
revealed the structural gap: the new "## Requests and messages" section (5e77.1)
is CONTENT the phase loop never routes to. The agent did a full, high-quality DOM
pass (route-refinement guidance worked — it cited it verbatim and split the
catch-all `/lightning/**` into a `Home` view), then STOPPED at Phase 3's "Done
when" — which mentions only validate / 0-orphaned / component quality, nothing
about `requests:`/`messages:`. It explicitly logged: "the skills describe these,
but the task scoped me to the page (DOM)… noting it as an available next step
rather than pretending I did it."

When pointed at runtime directly (follow-up turn), the SAME agent used the
sections successfully end-to-end and live — so the content is right; only the
WORKFLOW wiring is missing.

Fix (authoring SKILL.md):
- Add a runtime step/phase to the per-page loop (after DOM coverage): "reproduce
  traffic, read `network list`/`console list`, name meaningful endpoints +
  extract properties, name recurring console/exception patterns."
- Add `requests:`/`messages:` to the Phase 3 "Done when" checklist so the exit
  condition includes runtime coverage, not just 0-orphaned DOM.
- Cross-link the new "## Requests and messages" section from the loop so it isn't
  siloed reference material.

#### 2026-08-18T15:12:44Z

Shorn: landed in PR #223 (merged, commit 31ae338 on main). Issue #222 closed.