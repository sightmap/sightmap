---
id: sightmap-59ee
title: Sightmap session discovery issues
status: shorn
type: bug
priority: 1
created: '2026-07-27T16:49:53Z'
source: https://github.com/sightmap/sightmap/issues/125
---

**Still broken — session discovery (crisp repro):**

```
sightmap browser start -headless -sightmap-dir app/.sightmap -url http://localhost:5199/   # (nohup'd)
sightmap browser status                 # → "○ no session"   (Chrome+daemon are alive!)
sightmap console list                   # → "no running session"
# but the session IS alive: daemon on 127.0.0.1:7891, CDP on 127.0.0.1:7892, .session present
cp app/.sightmap/.session ./.sightmap/.session
sightmap browser status                 # → "● running cdp=7892 … tabs (2)"   ✅
sightmap console list                   # → real messages ✅
```

**Root cause:** `start -sightmap-dir DIR` writes `DIR/.session`, but `status`/`console`/`network` read `./.sightmap/.session` (cwd default), and `console`/`network` don't accept `-sightmap-dir` at all. So any session started under a non-default `-sightmap-dir` is invisible to the query commands. Fix is presumably: resolve the session path from the same `-sightmap-dir` everywhere (and let `console`/`network` take the flag), or key sessions off the fixed port rather than a cwd file.

#### 2026-12-22T21:53:11Z

*yak-tidy-2212*

Triage against v0.43.0 says likely fixed by code inspection (59ee: `status`, `console`, `network` all take `--sightmap-dir`; c9d3: the extension resolver matches `:param`, #510). Rerun the repro, then shear.

#### 2026-12-22T22:18:21Z

*yak-tidy-2212*

Shearing as fixed (Joel: shear what looks fixed and regrow if it recurs). `browser status`, `console list`, `network list` and the other devtools commands all take `--sightmap-dir`, which keys the session lookup (`cmd_devtools.go`). A live repro was not possible here: Chrome would not launch inside the agent sandbox. GitHub #125 closed with it.

#### 2026-12-22T22:18:22Z

*yak-tidy-2212 · kind: move · from: hairy · to: shaving · thread: ksQQra4Mqt-1RaqlOPxk4d5HZJLOAMg8P5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-12-22T22:18:22Z

*yak-tidy-2212 · kind: move · from: shaving · to: shorn · thread: ksQQra4Mqt-1RaqlOPxk4d5HZJLOAMg8P5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: shaving -> shorn

#### 2026-12-22T22:18:22Z

*yak-tidy-2212 · kind: change · section: none*

No user-facing change.
