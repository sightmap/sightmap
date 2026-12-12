---
id: sightmap-8a02
title: browser stop kills other sessions whose profile path has this one as a prefix
status: hairy
type: bug
priority: 3
created: '2026-12-12T18:58:55Z'
parent: sightmap-cd4b
---

runStop's fallback, reapByProfile and profileProcessAlive (go/cmd/sightmap/sysproc_unix.go), use pkill/pgrep -f PROFILE_PATH, a regex substring match on any process's command line. When there's no session file, or the recorded pgid/port look alive, 'browser stop' on a corpus whose default profile is ~/.sightmap/profiles/todo also matches Chrome running with --user-data-dir=~/.sightmap/profiles/todo-next (or any path with that prefix, or with regex metacharacters). It then SIGKILLs another session's browser. This was seen when a corpus was renamed from todo-next to todo: the old session died. Fix: match the exact --user-data-dir argument (anchored, with the flag and a terminator, regex-escaped), or better, identify processes by recorded pid/pgid and by reading each candidate's argv. Add a test with two profiles where one is a prefix of the other.
