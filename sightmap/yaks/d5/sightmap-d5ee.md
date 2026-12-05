---
id: sightmap-d5ee
title: 'Browser daemon: agent-friendly launch (detach + headless/sandbox auto-handling + honest status)'
status: shorn
type: task
priority: 1
created: '2026-08-26T13:58:46Z'
tags:
- browser
- daemon
- cli
- docs
- reliability
source: https://github.com/sightmap/sightmap/issues/126
---

Umbrella for making `sightmap browser start` work sanely for the DEFAULT agent
driving model (one-shot shells, headless Linux, sandboxed/containerized hosts).
This is a recurring first-run blocker: agents invoke `start` inline and hang
forever (it's a foreground daemon), and even when backgrounded the session dies
between commands or Chrome refuses to launch. Merges the doc gaps (6689) and the
durability fix (c1d2/#126) and broadens #126 to the whole launch problem space.

## The problem space (all surfaced by real agent runs)
1. **Foreground blocking.** `start` holds the shell for the session; an agent
   whose shell runs each command to completion hangs. (docs: 6689; tool: c1d2)
2. **Reaped daemon.** Backgrounded (`nohup ... &`) it's still reaped when the
   one-shot shell tears down, so the session is lost between commands. Real fix:
   fully daemonize (setsid/double-fork) + `--detach` that returns 0. (c1d2/#126)
3. **Headless host.** No `$DISPLAY` -> Chrome dies "Missing X server or
   $DISPLAY"; today you must pass `--headless`. (new child; docs in 6689)
4. **Sandbox.** Chrome's zygote sandbox needs unprivileged user namespaces;
   hosts that clamp them (AppArmor on Ubuntu 23.10+, many containers) fail with
   "No usable sandbox" and need `--no-sandbox`. sightmap auto-adds it ONLY for
   euid 0 (finalChromeArgs); a NON-root clamped host isn't covered. (new child;
   docs in 6689)
5. **Honest status.** `status` can report `running` when the launcher was
   reaped but an orphaned Chrome survives (it probes CDP, not the :7891 server).
   (c1d2/#126)

## Root-cause notes (verified)
- Sandbox vs headless are ORTHOGONAL and neither is arch-specific: "No usable
  sandbox" = kernel/AppArmor unprivileged-userns clamp (fix `--no-sandbox`);
  "Missing $DISPLAY" = no display (fix `--headless`). linux-arm64 was incidental.
- Errors are already surfaced well (boundedBuffer.tailReport shows Chrome's
  stderr on a launch failure) — a clear message, not a silent hang. The gap is
  auto-handling + an explicit actionable hint, not visibility.
- Progress since the original findings: the overlay HTTP server on :7891 now
  starts on a clean launch (old finding-1 "nothing on 7891" is gone), and
  `status` distinguishes `○ no session` / `● running`.

## Children
- c1d2 (#126) — tool: detach/durable daemon + honest status.
- 6689 — docs/skill: blocking-daemon guidance + headless/`--no-sandbox` advice
  (+ its existing browser-CLI consistency items).
- (new) headless/sandbox auto-handling + actionable launch-error hints.

#126 is reshaped to cover this whole tool problem space; the doc side (6689) is
the stopgap until the tool fixes land, after which the skill can shrink to
"use `--detach` (auto-handles headless/sandbox) in scripts/agents."

#### 2026-08-26T15:09:23Z

Full herd implemented as a 3-PR stack (stack #278): #276 (c1d2 detach + honest status, verified E2E on headless Chrome) <- #277 (2eac headless/sandbox) <- #279 (6689 daemon-lifecycle docs). All build/vet/gofmt/test green incl. GOOS=windows; each PR carries a changeset (minor for --detach, patch for the rest). Awaiting review/merge; release once merged. 6689 retains a few tangential CLI-consistency items outside d5ee's scope.