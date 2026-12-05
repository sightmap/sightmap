---
id: sightmap-e74c
title: 'SEP-0010 skill: rewrite authoring property guidance'
status: shorn
type: hairy
priority: 3
created: '2026-08-28T03:36:07Z'
parent: sightmap-3b7f
depends_on:
- sightmap-3d10
tags:
- sightmap
- sep-0010
- skill
---

Rewrite the Property extraction section of skills/sightmap-authoring/SKILL.md to the four-mode grammar and the promote-a-sub-element-to-a-child-component pattern; remove the Transforms subsection and the two transform examples; fix the request-properties note that says transform vocabulary is the same as component properties (request/message transform stays; component transform is gone). Check sightmap-browser SKILL.md for property/extract mentions. Regenerate the committed copy under go/skills via go generate ./skills/... from go/ and commit both (CI fails on drift). DOUBLE-CHECK: no inner_text/text_only/inner_html/transform left in either skill; skill examples validate; go/skills drift check is green; a changeset is added since the skill change is user-facing.

#### 2026-08-28T15:55:51Z

SCOPE EXPANDED: skill must remove ALL transform references, not just component ones. Component section: drop the transform: 'match:...' examples (and note match: was never even in the spec). Request-properties section: remove the transform bullet (currently 'same vocabulary as component properties') and drop transform from the source->field->pattern->transform line -> source->field->pattern. Verify no transform mentions remain in either skill after edit.

#### 2026-08-28T17:36:01Z

PR #290 open (branch sep-0010-skill, based on main - independent of the library stack). DONE: authoring skill rewritten to the four tree-closed extract forms (text/attr=/PATH.prop/exists:Child) + promote-to-child pattern; removed Transforms subsection (+match: + RE2 guidance), the :has() and AssemblyCheckbox transform examples, the inner_text/raw-CSS review-pass example, and the request-properties transform bullet (now source->field->pattern). Regenerated go/skills copy (drift green); build OK; changeset (patch). sightmap-browser skill needed no change (references properties generically, no transform/DOM-mode mentions).