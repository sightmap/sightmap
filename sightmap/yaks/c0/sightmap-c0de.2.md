---
id: sightmap-c0de.2
title: PR 216 — confirm mergeability + resolve the missed generate step
status: shorn
type: chore
priority: 2
created: '2026-08-17T14:00:00Z'
tags:
- browser
- docs
---

PR 216 (`feat/browser-attach`) is approved. GH API says MERGEABLE and its tip
already merged main. Verify a clean local trial merge to main.

Nathan's nit points at spec/v1/schema.md:562 and generated
docs/reference/schema.md:573. 216 itself touches no spec/docs files, so this is
likely: (a) spec prose that should be updated now features are implemented,
and/or (b) generate drift (docs/reference/schema.md regenerated from
spec/v1/schema.md via docs/scripts/sync-spec.mjs; CI has a sync check). Also
check embedded-skills drift (`go generate ./skills/...`). Determine whether the
fix belongs in 216 or a separate follow-up.

## Findings (2026-08-17)
- 216 trial-merges into main with ZERO conflicts. The GH-UI "conflicts" were
  stale; 216 tip `10f0b2b` already merged main in.
- NO generate drift on main: ran `node docs/scripts/sync-spec.mjs` and
  `go generate ./skills/...` -> `git status` clean. Docs page + embedded skills
  in sync. So there is no mechanical missed generate step.
- Nathan's nit is a STALE SPEC NOTE, not drift: schema.md:562 (+docs:573) still
  says the reference SDK "does not evaluate live activity ... resolves no
  source/field/pattern ... matches no messages: entry". That's now false —
  request_extract.go / message_extract.go implement source->field->pattern->
  transform, and MessagesForRecord matches console records. Fixing it is a
  plain-PR prose update (not an SEP), but it's out of 216's scope and the
  "conformance fixtures" clause needs the spec author's call. Recommend a
  separate follow-up; draft text handed to user.
- 216 itself needs no code change: approved (nrodd+jurassix), mergeable. Ready
  to land (branch-protected; user triggers the merge).
