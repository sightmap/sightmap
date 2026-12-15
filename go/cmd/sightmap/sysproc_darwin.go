//go:build darwin

package main

import (
	"os"

	"golang.org/x/sys/unix"
)

// argvBoundariesKept says profilePIDs compares each process's argv with its
// arguments intact, so a profile path with a space in it is told apart from a
// shorter one that is its prefix.
const argvBoundariesKept = true

// profilePIDs lists the processes started with --user-data-dir equal to
// profilePath, compared exactly (see argvUsesProfile) against the argv that
// sysctl KERN_PROCARGS2 returns for each process. A process that can't be read
// (it exited, or belongs to another user: EPERM) is skipped.
func profilePIDs(profilePath string) []int {
	if profilePath == "" {
		return nil
	}
	list, err := unix.SysctlKinfoProcSlice("kern.proc.all")
	if err != nil {
		return nil
	}
	var procs []procArgv
	for _, k := range list {
		pid := int(k.Proc.P_pid)
		b, err := unix.SysctlRaw("kern.procargs2", pid)
		if err != nil {
			continue
		}
		procs = append(procs, procArgv{pid: pid, argv: parseProcArgs2(b)})
	}
	return pidsWithProfile(procs, profilePath, os.Getpid())
}
