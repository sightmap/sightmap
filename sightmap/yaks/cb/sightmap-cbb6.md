---
id: sightmap-cbb6
title: 'docs(skills): sync authoring + browser skills to offline-extraction/eval changes (#299/#301/#302)'
status: shorn
type: docs
priority: 2
created: '2026-09-02T17:56:36Z'
tags:
- docs
- authoring
source: https://github.com/sightmap/sightmap/issues/307
---

The skills weren't updated when three recently-merged/released changes altered extraction/eval behavior. Fix the SOURCE skills (skills/…), then 'go generate ./skills/...' to refresh the committed go/skills/ copy (CI checks drift); re-vendors downstream (e.g. subtext) on next publish/pin. Do NOT hand-edit the vendored copies.
Three edits:
1) #301 offline-attr-capture (938ee8d): authoring SKILL.md ~L140 still scopes offline attribute matching to class/id — broaden to 'every attribute matches offline' (minus injected sightmap ids + framework _ng* scoping attrs); attr=NAME + [value=…]/[data-*=…] now resolve offline.
2) #299 offline-text-parity (91c02a5): authoring SKILL.md ~L388 'text' extract mode — add the rendered-text (innerText) fallback for role-less nodes.
3) #302 eval-await-promise (6c78875): browser SKILL.md ~L65 eval entry — note a returned promise is awaited.
Bonus: sweep corpora for now-false 'offline-blind'/'runtime-only' caveats. Full detail + proposed wording in the linked issue #307.

#### 2026-09-02T20:21:08Z

PR up: https://github.com/sightmap/sightmap/pull/308 (Fixes #307). 5 files: source skills/{sightmap-authoring,sightmap-browser}/SKILL.md + regenerated go/skills copies + a patch changeset. go build clean, go generate leaves no drift. Awaiting review/CI (go + docs workflows); shear on merge. Downstream re-vendors into subtext on next @sightmap/sightmap pin.

#### 2026-09-06T23:07:40Z

Shorn: PR #308 merged to main 2026-09-02 (Fixes #307). Authoring + browser skills synced to the #299/#301/#302 offline-extraction/eval changes; embedded go/skills/ regenerated (no drift); patch changeset.