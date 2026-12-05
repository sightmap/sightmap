---
id: sightmap-e4f7
title: 'dom.attr: a present but empty attribute reads the same as an absent one'
status: shorn
type: task
priority: 3
created: '2026-11-21T04:30:10Z'
parent: sightmap-cd4b
tags:
- agent-pilot
prs:
- https://github.com/sightmap/sightmap/pull/565
---

#### 2026-11-21T04:30:11Z

*agent*

Boolean data-* hooks (data-selected="", data-unread="") resolve to nothing, so get/expect can't tell selected from unselected; checks fall back to eval or wait-for --selector. refine() in match/component_props.go and resolver.js drops "" on purpose and a test asserts it, and SEP-0003/0010 say empty values are omitted. Needs a spec decision (SEP): e.g. dom.attr yields "" for a carried empty attribute, or a dom.has / presence form. Found by a pre-pass prototype.

#### 2026-11-21T21:17:22Z

*agent · kind: move · from: hairy · to: shaving · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAHRPMpIBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-11-21T21:17:22Z

*agent*

Joel chose a presence form (2026-11-21). Branch dom-has (c4c0585, stacked on navigate-redirect-wait, pushed origin+local): extract { from: dom.has, path: ATTR } yields "true" when the node carries the attribute (even empty), "false" otherwise; withheld under block only; no pattern. Go matcher + extension resolver (+content.js sync), validation, JSON schema, spec/v1/schema.md (marked provisional), authoring skill, tests (Go + jest), changeset (minor). SEP deferred by Joel. Verified live on the pilot app: InboxRow[selected=true] / --prop unread=false resolve.

#### 2026-11-21T22:48:36Z

*agent · kind: move · from: shaving · to: shorn · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAHRPMpIBxBCA0aLJyrhJPreUvVwLftHG*

moved: shaving -> shorn

#### 2026-11-24T18:15:56Z

*agent*

Code in review: PR #565 (stack #567, dom-has-pr, commit 9bcc955). Possibly wants an SEP for spec/v1's extract sources; asked in the PR.

#### 2026-11-24T18:40:43Z

*agent · kind: move · from: shorn · to: hairy · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAHRPMpIBxBCA0aLJyrhJPreUvVwLftHG*

moved: shorn -> hairy

#### 2026-11-24T18:40:44Z

*agent · kind: move · from: hairy · to: shaving · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAHRPMpIBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-11-24T18:41:13Z

*agent*

Back to shaving: the code is written but not merged. It is in review as [sightmap#565](https://github.com/sightmap/sightmap/pull/565), part of stack [#567](https://github.com/sightmap/sightmap/pull/564), so this yak shears when that PR merges to `main`, not before.

#### 2026-12-03T05:44:54Z

*Joel Webber · kind: move · from: shaving · to: shorn*

moved: shaving -> shorn

#### 2026-12-03T05:44:54Z

*Joel Webber · kind: change*

Merged
