package main

import (
	"encoding/binary"
	"strconv"
	"strings"
)

// userDataDirFlag is the Chrome flag sightmap launches a session with
// (cmd_browser_start.go) and that identifies the session's profile.
const userDataDirFlag = "--user-data-dir="

// argvUsesProfile reports whether a process whose argv is argv was started with
// --user-data-dir equal to profile, exactly: either one `--user-data-dir=<path>`
// argument or a `--user-data-dir` argument followed by `<path>`. The whole
// argument is compared, so argv keeps its boundaries and a space inside a path
// is just a character.
//
// A substring match is wrong here: ~/.sightmap/profiles/todo is a prefix of
// ~/.sightmap/profiles/todo-next (and of "todo next"), so "stop" on one would
// hit the other, and a path containing regex metacharacters matches things it
// names nothing like. A trailing slash on either side is not a difference.
func argvUsesProfile(argv []string, profile string) bool {
	profile = strings.TrimRight(profile, "/")
	if profile == "" {
		return false
	}
	for i, a := range argv {
		if v, ok := strings.CutPrefix(a, userDataDirFlag); ok {
			if strings.TrimRight(v, "/") == profile {
				return true
			}
		} else if a == strings.TrimSuffix(userDataDirFlag, "=") && i+1 < len(argv) {
			if strings.TrimRight(argv[i+1], "/") == profile {
				return true
			}
		}
	}
	return false
}

// argsUseProfile is argvUsesProfile for a command line whose argv was already
// joined with spaces, as `ps` prints it. The boundaries are gone, so it can't
// tell the end of the path from the next argument: a browser on "/p/My Profile"
// also matches "/p/My". It is used only where argv can't be read directly
// (Unixes other than Linux and macOS).
//
// The flag must start a token, and its value must be the whole profile path:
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

// psProc is one line of `ps -axww -o pid=,args=`.
type psProc struct {
	pid  int
	args string
}

// parsePS parses `ps -axww -o pid=,args=` output, skipping lines it can't read.
func parsePS(out string) []psProc {
	var procs []psProc
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		pid, rest, ok := strings.Cut(line, " ")
		if !ok {
			continue
		}
		n, err := strconv.Atoi(pid)
		if err != nil {
			continue
		}
		procs = append(procs, psProc{pid: n, args: strings.TrimSpace(rest)})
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

// procArgv is one process with its argv as the kernel holds it, so a space
// inside an argument is still inside one argument.
type procArgv struct {
	pid  int
	argv []string
}

// pidsWithProfile returns the pids in procs whose --user-data-dir is profile,
// leaving out `self`.
func pidsWithProfile(procs []procArgv, profile string, self int) []int {
	var pids []int
	for _, p := range procs {
		if p.pid != self && argvUsesProfile(p.argv, profile) {
			pids = append(pids, p.pid)
		}
	}
	return pids
}

// splitCmdline splits the contents of Linux's /proc/<pid>/cmdline: the
// arguments, each ended by a NUL. An empty file (a kernel thread, a zombie)
// has no arguments.
func splitCmdline(b []byte) []string {
	if len(b) == 0 {
		return nil
	}
	return strings.Split(strings.TrimSuffix(string(b), "\x00"), "\x00")
}

// parseProcArgs2 reads the argv out of a macOS KERN_PROCARGS2 buffer: a native
// int32 argc, the executable path and the NULs that pad it, then argc
// NUL-terminated arguments (the environment follows, unread). It returns nil
// for a buffer that doesn't have that shape.
func parseProcArgs2(b []byte) []string {
	if len(b) < 4 {
		return nil
	}
	argc := int(int32(binary.NativeEndian.Uint32(b)))
	rest := b[4:]
	// Skip the exec path, then the padding NULs after it.
	i := 0
	for i < len(rest) && rest[i] != 0 {
		i++
	}
	for i < len(rest) && rest[i] == 0 {
		i++
	}
	rest = rest[i:]
	var argv []string
	for len(argv) < argc {
		j := 0
		for j < len(rest) && rest[j] != 0 {
			j++
		}
		if j == len(rest) {
			return nil // truncated: fewer arguments than argc
		}
		argv = append(argv, string(rest[:j]))
		rest = rest[j+1:]
	}
	return argv
}
