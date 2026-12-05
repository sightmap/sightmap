---
id: sightmap-5c0d
title: 'Flip SEP-0006 status Draft -> Accepted (landed: in schema + Go impl, amended by 0010)'
status: shorn
type: task
priority: 3
created: '2026-09-10T21:37:51Z'
tags:
- docs
---

#### 2026-09-10T21:38:22Z

*Joel Webber*

Flipped status Draft -> Accepted + bumped updated date, on branch chore/accept-sep-0006. Rationale: messages entity is in the JSON schema + fully implemented in Go (message.go/message_extract.go/validate_message.go) and already amended by SEP-0010, so Draft was stale. One-line doc change; ready to PR.