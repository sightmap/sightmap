---
id: sightmap-e635
title: 'extract mode for form-control values (SEP): capture records ComponentNode.Value but no extract can read it'
status: hairy
type: task
priority: 2
created: '2026-09-23T15:13:04Z'
---

#### 2026-09-23T15:13:27Z

*Joel Webber*

Found while driving burrito for jev-67d2 (jev herd). A form control's CURRENT VALUE is not extractable today.

Evidence (burrito checkout, 7 .text-field-input fields filled via sightmap browser fill):
- DOM property i.value = '742 Evergreen Terrace' etc. (typed text present)
- DOM ATTRIBUTE i.getAttribute('value') = null for every field — React never reflects typed text to the attribute, so extract: attr=value can never work on a controlled input (which is most real apps).
- The CAPTURE is fine: the .snap.tree.json records it as node.value ('742 Evergreen Terrace', 'Springfield', ...). The data is right there.
- But resolveExtract (go/match/component_props.go) supports only: text | raw_text | attr=NAME | PATH.prop | exists:PATH. None reads ComponentNode.Value.

Consequence: authors reach for extract: text, which returns node.Name = the field's ACCESSIBLE NAME = its label. That is why burrito's corpus shows [Input value='Street'] on a field actually containing '742 Evergreen Terrace' — a silently WRONG property that looks plausible. So this isn't just a missing feature; the current workaround is actively misleading.

Proposal: add a 'value' extract mode returning ComponentNode.Value (present: form controls). Needs an SEP (extract vocabulary is normative, spec/v1/schema.md) + validate_component.go checkExtractMode + match/component_props.go resolveExtract. Also worth considering whether 'text' should prefer Value over Name for form controls, or whether that would be too magic.

Downstream: unblocks the D case in jev-67d2/jev-f2ec (capture an input's typed value as a property); the golden expectation is deliberately NOT authored in jev until this lands, to avoid a permanently-red assertion.