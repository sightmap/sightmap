---
id: sightmap-9e81
title: browser start before .sightmap exists silently drives a foreign session (missing session-file fallback)
status: shorn
type: bug
priority: 2
created: '2026-09-03T03:17:23Z'
tags:
- browser
- cli
- daemon
---

Surfaced while an agent ran a fresh sightkick E2E on this machine. Repro: run 'sightmap browser start --detach --url URL --profile P' in a dir where .sightmap/ does NOT yet exist. The daemon can't write .sightmap/.session ('walk ".sightmap": no such file or directory') but stays alive 'sessionless'. Subsequent eval/sel-probe/tabs then SILENTLY fall back to the default CDP port (7892) — which, if another sightmap session is already running there (a concurrent jetblue session was), means the client drives a DIFFERENT agent's tab and returns a foreign site's DOM with NO error. Cost the agent its biggest detour (probes returning the wrong site's DOM, no signal why). Fixes: (a) 'start' should create/require .sightmap/ and FAIL LOUDLY if it can't persist .session, rather than continuing sessionless; (b) when a client command falls back to a default port whose session doesn't match the requested profile/session, WARN (or error) instead of silently attaching to a foreign tab; (c) reinforce 'init before start' in guidance. Parallel agents on one host will keep hitting this.

#### 2026-09-03T03:29:20Z

Shipped: PR #312 (branch fix/browser-start-loud-session). start now MkdirAll's the corpus dir up front (per-corpus .session, not the shared TMPDIR file) and errors + tears down Chrome if it still can't persist the session, on both launched and --attach paths. Client resolveCDPAddr refactored to cdpAddrForDir (pure, tested) which warns on default-port fallback. Docs + browser skill updated (embedded regen), changeset (patch). Local-only: no yak IDs upstream; framed generically (no sightkick/jetblue). Fixes (a) and (b) fully; (c) covered via the start-row guidance.