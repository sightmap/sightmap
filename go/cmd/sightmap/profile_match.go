package main

import (
	"strconv"
	"strings"
)

// userDataDirFlag is the Chrome flag sightmap launches a session with
// (cmd_browser_start.go) and that identifies the session's profile.
const userDataDirFlag = "--user-data-dir="

// argsUseProfile reports whether a process command line (the space-joined argv
// that ps prints) was started with --user-data-dir equal to profile, exactly.
//
// A substring match is wrong here: ~/.sightmap/profiles/todo is a prefix of
// ~/.sightmap/profiles/todo-next, so "stop" on one would hit the other, and a
// path containing regex metacharacters matches things it names nothing like.
// So the flag must start a token, and its value must be the whole profile path:
// the path is followed by the end of the line or a space (the next argument),
// optionally after a trailing slash.
func argsUseProfile(args, profile string) bool {
	profile = strings.TrimRight(profile, "/")
	if profile == "" {
		return false
	}
	want := userDataDirFlag + profile
	for i := 0; ; {
		j := strings.Index(args[i:], want)
		if j < 0 {
			return false
		}
		start, end := i+j, i+j+len(want)
		atTokenStart := start == 0 || args[start-1] == ' '
		rest := strings.TrimPrefix(args[end:], "/")
		if atTokenStart && (rest == "" || rest[0] == ' ') {
			return true
		}
		i = start + 1
	}
}

// psProc is one line of `ps -axo pid=,args=`.
type psProc struct {
	pid  int
	args string
}

// parsePS parses `ps -axo pid=,args=` output, skipping lines it can't read.
func parsePS(out string) []psProc {
	var procs []psProc
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		sp := strings.IndexByte(line, ' ')
		if sp < 0 {
			continue
		}
		pid, err := strconv.Atoi(line[:sp])
		if err != nil {
			continue
		}
		procs = append(procs, psProc{pid: pid, args: strings.TrimSpace(line[sp+1:])})
	}
	return procs
}

// pidsUsingProfile returns the pids in procs whose --user-data-dir is profile,
// leaving out `self`.
func pidsUsingProfile(procs []psProc, profile string, self int) []int {
	var pids []int
	for _, p := range procs {
		if p.pid != self && argsUseProfile(p.args, profile) {
			pids = append(pids, p.pid)
		}
	}
	return pids
}
