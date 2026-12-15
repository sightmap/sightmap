//go:build linux

package main

import (
	"os"
	"strconv"
)

// argvBoundariesKept says profilePIDs compares each process's argv with its
// arguments intact, so a profile path with a space in it is told apart from a
// shorter one that is its prefix.
const argvBoundariesKept = true

// profilePIDs lists the processes started with --user-data-dir equal to
// profilePath, compared exactly (see argvUsesProfile) against the argv in each
// /proc/<pid>/cmdline, where arguments are NUL-separated. A process that can't
// be read (it exited, or belongs to someone else under hidepid) is skipped.
func profilePIDs(profilePath string) []int {
	if profilePath == "" {
		return nil
	}
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil
	}
	var procs []procArgv
	for _, e := range entries {
		pid, err := strconv.Atoi(e.Name())
		if err != nil {
			continue
		}
		b, err := os.ReadFile("/proc/" + e.Name() + "/cmdline")
		if err != nil {
			continue
		}
		procs = append(procs, procArgv{pid: pid, argv: splitCmdline(b)})
	}
	return pidsWithProfile(procs, profilePath, os.Getpid())
}
