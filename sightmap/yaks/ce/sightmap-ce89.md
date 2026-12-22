---
id: sightmap-ce89
title: 'SEP: deprecate the v1 signals: subset (SEP-0007) now that behavioural signals live in sightkick'
status: hairy
type: task
priority: 3
created: '2026-12-22T21:45:25Z'
tags:
- spec
- sep
---

v1 carries a small slice of SEP-0007: a corpus-root `signals:` entry (`name`, `ref` to one component or view, `tags`) that names the boolean of that entity's current state (`spec/v1/schema.md`, "Signal"; SEP-0016 added tags). The rest of SEP-0007 (request and message refs, filters, evaluation) never shipped, and the design work to generalize it ([sightmap-ba02](/sightmap/yaks/ba/sightmap-ba02.md)) is now obviated: behavioural signals live in sightkick, over the corpus, and the sightmap describes the site's structure only.

That leaves two different things called "signal": sightmap's named state predicate and sightkick's pattern over events and states. Nothing in this repo evaluates `signals:` (it is loaded, validated, id-able and tag-merged, nothing more: `go/sightmap/signal.go`, `validate_signal.go`), and a sightkick state (`state: QUERY`, `{at: VIEW}`) already says what a v1 signal says.

## Proposal

An SEP that deprecates `signals:` (warn on load, keep parsing through v1), marks SEP-0007 Withdrawn (or Superseded, pointing at sightkick), and removes it at the next major version. Update `schema.md`, the JSON schema, the 017/034 conformance fixtures, the docs and the authoring skill together.

## Before starting

Confirm no downstream consumer reads `signals:` from a corpus (the capture side included).
