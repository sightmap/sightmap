---
id: sightmap-8a02
title: browser stop kills other sessions whose profile path has this one as a prefix
status: shaving
type: bug
priority: 3
created: '2026-12-12T18:58:55Z'
parent: sightmap-cd4b
source: https://github.com/sightmap/sightmap/issues/617
prs:
- https://github.com/sightmap/sightmap/pull/618
---

runStop's fallback, reapByProfile and profileProcessAlive (go/cmd/sightmap/sysproc_unix.go), use pkill/pgrep -f PROFILE_PATH, a regex substring match on any process's command line. When there's no session file, or the recorded pgid/port look alive, 'browser stop' on a corpus whose default profile is ~/.sightmap/profiles/todo also matches Chrome running with --user-data-dir=~/.sightmap/profiles/todo-next (or any path with that prefix, or with regex metacharacters). It then SIGKILLs another session's browser. This was seen when a corpus was renamed from todo-next to todo: the old session died. Fix: match the exact --user-data-dir argument (anchored, with the flag and a terminator, regex-escaped), or better, identify processes by recorded pid/pgid and by reading each candidate's argv. Add a test with two profiles where one is a prefix of the other.

#### 2026-12-12T20:02:16Z

*signals-design*

Fixed in PR 618 (issue 617), not merged. reapByProfile/profileProcessAlive now list processes with ps and signal only those whose --user-data-dir equals the profile path exactly (go/cmd/sightmap/profile_match.go), instead of pkill/pgrep -f substring regex. Two real-process tests (todo vs todo-next, a.b vs aXb) fail on the old code and pass now; gofmt clean, go test ./... green, windows build ok. No other pkill/pgrep in go/.

#### 2026-12-14T20:41:52Z

*signals-design · kind: move · from: hairy · to: shaving · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAJm69pIBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-12-14T20:41:53Z

*signals-design*

PR https://github.com/sightmap/sightmap/pull/618 is open and waiting on Joel's review (2026-12-14). Until it merges, local/integration in Joel's sightmap checkout combines it with the other open PRs; ~/.local/bin/sightmap-int is built from that branch. Shear when the PR merges.

#### 2026-12-14T22:49:32Z

*herd-cd4b-review*

Claim (herd-cd4b-review): worker stop-fb-1 addresses Clint's and Indent's review feedback on PR #618 as a follow-up commit pushed to its branch. Scope and decisions are in the sightmap-cd4b batch note. Evidence: gofmt, go test ./..., plus the new CI-run tests named in the brief. The herd shears after merge.
