//go:build !windows && !linux && !darwin

package main

import (
	"os"
	"os/exec"
)

// argvBoundariesKept is false here: profilePIDs reads processes with ps, which
// joins argv with spaces.
const argvBoundariesKept = false

// profilePIDs lists the processes started with --user-data-dir equal to
// profilePath, read from `ps` and compared exactly, not as a substring.
//
// Limitation: ps prints argv joined with spaces, so the end of the path can't
// be told from the next argument. A browser on "/tmp/todo next" is therefore
// taken for one on "/tmp/todo". Linux and macOS read argv directly and don't
// have this problem.
//
// Best-effort: a ps failure means none.
func profilePIDs(profilePath string) []int {
	if profilePath == "" {
		return nil
	}
	out, err := exec.Command("ps", "-axww", "-o", "pid=,args=").Output()
	if err != nil {
		return nil
	}
	return pidsUsingProfile(parsePS(string(out)), profilePath, os.Getpid())
}
