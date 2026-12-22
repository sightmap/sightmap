---
id: sightmap-2ff2
title: 'SEP: declared value sets on component and request properties'
status: hairy
type: task
priority: 3
created: '2026-12-08T22:35:14Z'
---

Properties today carry only name + extract; Payload fields have a free-text type. A builder working from a corpus can't tell which values a property takes (a rebuilt test app invented an extra status value). Proposal: an optional values: list on componentProperty and requestProperty (each value with an optional description), meaning closed: a value outside the set is a defect. Validation stays structural; consumers lint against it (sightkick coverage lint, sightkick-ce6b): observed values outside the set, declared values no check reaches. Needs an SEP; schema.md + JSON schema + examples in one change.

#### 2026-12-22T21:52:34Z

*yak-tidy-2212*

Moved out of [sightmap-cd4b](/sightmap/yaks/cd/sightmap-cd4b.md) (browser gaps): this is a spec/authoring/coverage concern.
