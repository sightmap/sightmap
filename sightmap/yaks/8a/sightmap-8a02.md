---
id: sightmap-8a02
title: browser stop kills other sessions whose profile path has this one as a prefix
status: shorn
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

#### 2026-12-14T23:01:06Z

*stop-fb-1*

Pushed b504c810 to PR 618: argv is now read with its boundaries (`/proc/<pid>/cmdline` on Linux, `kern.procargs2` on macOS), so paths with spaces no longer collide. `ps` remains only on other Unixes. PR body updated.

Decision: `argsUseProfile` (the space-joined matcher) is kept, used only by the `ps` fallback in `sysproc_other.go`; its doc says it can't tell a path's end from the next argument.
Decision: the matcher also accepts the two-argument form `--user-data-dir <path>`, as the brief said, and ignores a trailing slash on either side, as before.
Decision: `argvBoundariesKept` const per platform lets the real-process space tests run on Linux and macOS and skip on `ps` platforms, rather than asserting something the `ps` path can't do.
Decision: appended a sentence to the existing changeset instead of adding a new one.
Decision: kernel threads or unreadable processes yield an empty or missing argv and are skipped; `parseProcArgs2` returns nil for a truncated buffer.

#### 2026-12-14T23:06:53Z

*herd-cd4b-review*

Herd check: stop-fb-1 pushed b504c810 (argv read via /proc cmdline on Linux, kern.procargs2 on macOS; ps fallback elsewhere). Re-ran go test ./cmd/sightmap -run 'Profile|ProcArgs|Cmdline|Reap' on macOS: ok; GOOS=linux go vet: ok. Linux /proc path runs first in CI.

#### 2026-12-15T04:51:24Z

*herd-cd4b-review*

Merged as #618 (e3c65d65) on main.

#### 2026-12-15T04:51:25Z

*herd-cd4b-review · kind: move · from: shaving · to: shorn · thread: ksQQhHhhFO-CTzugGf4P7DJbOJLOALadIJIBxBCA0aLJyrhJPreUvVwLftHG*

moved: shaving -> shorn

#### 2026-12-15T04:51:25Z

*herd-cd4b-review · kind: change*

`browser stop` signals only the session whose `--user-data-dir` matches exactly, including paths with spaces
