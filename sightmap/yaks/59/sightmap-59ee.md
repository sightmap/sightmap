---
id: sightmap-59ee
title: Sightmap session discovery issues
status: hairy
type: bug
priority: 1
created: '2026-07-27T16:49:53Z'
source: https://github.com/sightmap/sightmap/issues/125
---

**Still broken — session discovery (crisp repro):**

```
sightmap browser start -headless -sightmap-dir village/todo/.sightmap -url http://localhost:5199/   # (nohup'd)
sightmap browser status                 # → "○ no session"   (Chrome+daemon are alive!)
sightmap console list                   # → "no running session"
# but the session IS alive: daemon on 127.0.0.1:7891, CDP on 127.0.0.1:7892, .session present
cp village/todo/.sightmap/.session ./.sightmap/.session
sightmap browser status                 # → "● running cdp=7892 … tabs (2)"   ✅
sightmap console list                   # → real messages ✅
```

**Root cause:** `start -sightmap-dir DIR` writes `DIR/.session`, but `status`/`console`/`network` read `./.sightmap/.session` (cwd default), and `console`/`network` don't accept `-sightmap-dir` at all. So any session started under a non-default `-sightmap-dir` is invisible to the query commands. Fix is presumably: resolve the session path from the same `-sightmap-dir` everywhere (and let `console`/`network` take the flag), or key sessions off the fixed port rather than a cwd file.
