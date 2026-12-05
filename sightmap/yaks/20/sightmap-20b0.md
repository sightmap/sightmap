---
id: sightmap-20b0
title: 'browser start: stale .session + recycled port drives a FOREIGN Chrome (isPortAlive is not an identity check)'
status: hairy
type: task
priority: 2
created: '2026-09-25T16:20:19Z'
tags:
- browser
- session
---

Found while debugging [sightmap-1bde](/sightmap/yaks/1b/sightmap-1bde.md).

Repro (real, observed): sites/burrito/.sightmap/.session held {port:7892, pid:62074, serverPort:7891} from a session whose Chrome had long since died. A separate, live turbotax session had meanwhile been allocated those same ports (7891 HTTP / 7892 CDP). Running 'sightmap browser start' from the burrito dir printed:

  already running  cdp=7892  server=7891  (see 'sightmap browser status')

and, had it not been interrupted, would have gone on to CreateTab against the TURBOTAX Chrome and hand the caller a tab in the wrong browser with the wrong corpus.

Cause: cmd_browser_start.go:100-107 reads the session file and accepts it on liveness alone -

  existingInfo, _ := browser.ReadSessionInfo(*sightmapDir)
  if existingInfo.Port > 0 && isPortAlive(existingInfo.Port) { ...CreateTab... }

isPortAlive answers 'something is listening on 7892', not 'MY Chrome is listening on 7892'. Ports get recycled, so a stale session file plus an unlucky reallocation silently aliases two corpora onto one browser. The comment just above that block claims the session file 'only ever matches a prior session for THIS corpus - never another agent's browser', which is exactly the invariant that does not hold.

This is the same class of hazard the ':port wildcard' fix in startDevtoolsServer already guards against on the bind side; the client/adopt side has no equivalent check.

Fix options (cheap -> thorough):
1. Verify the recorded pid is still alive AND is a Chrome process before adopting (SessionInfo already carries pid + pgid). A dead pid should invalidate the file outright.
2. Cross-check the adopted CDP endpoint's identity: GET /json/version on the port and confirm the user-data-dir / profile matches SessionInfo.Profile.
3. Confirm the serverPort actually serves THIS corpus - /sightmap returns a 'site' field, so compare it to the expected site name before adopting.

(2) or (3) is the real fix - both make the check an identity check rather than a liveness check. (1) alone still loses to pid reuse, but would have caught this exact case.

Also worth considering: 'browser status' already probes CDP and removes the stale file when Chrome is gone, but it has the same blind spot - it would have reported the turbotax session as burrito's and healthy.

Blast radius: any machine running two or more concurrent sessions, which is the normal agent workflow. Failure is silent and confusing - snapshots and clicks all 'work', just against the wrong app.

#### 2026-09-25T16:22:35Z

*Joel Webber*

Discovered while debugging the overlay-globals gate; that fix is PR #465. This one is independent and unfixed.