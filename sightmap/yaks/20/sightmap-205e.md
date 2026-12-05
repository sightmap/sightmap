---
id: sightmap-205e
title: 'Review: SEP-0007'
status: shaving
type: task
priority: 3
created: '2026-11-03T15:11:43Z'
tags:
- review
---

Clint has updated the SEP-007 proposal (https://github.com/sightmap/sightmap/pull/114) to reflect our recent thinking, and it's ready for a review.

#### 2026-11-03T15:42:45Z

*delta:ksQQXrK_MSQ-RIaDrheDQJHuyJLOAEFoeJIBxBCA*

kind: move
from: hairy
to: shaving
thread: ksQQXrK_MSQ-RIaDrheDQJHuyJLOAEFoeJIBxBCA0aLJyrhJPreUvVwLftHG
---

moved: hairy -> shaving

#### 2026-11-03T15:42:46Z

*delta:ksQQXrK_MSQ-RIaDrheDQJHuyJLOAEFoeJIBxBCA*

Read-through only, no verdict yet. Reviewed PR 114 at `f419565` (8 commits, mergeable, one commit behind `main`), SEP-0007 on that branch, `spec/v1/schema.md` on `main` and on the PR, SEPs 0015/0016/0019/0020/0023, and the `sightmap-ba02` range-signals design arc.

Main findings, for discussion with Joel:

- PR 114 turns the shipped `signals:` (a boolean state predicate over component/view refs) into an event-emitting classification: adds `filter:`, request/message refs and normative signal-event semantics. Evaluation is not implemented in the Go SDK and no conformance fixture exercises it.
- It conflicts with `sightmap-ba02` on three points: tag-in-place vs separate event, component ref = appearance (not click), and `filter:` as a surface the `where:` grammar would replace.
- It leans on SEP-0023, which is still Draft.