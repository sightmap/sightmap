//go:build !windows

package main

import (
	"os"
	"os/exec"
	"syscall"
	"time"
)

// setSysProcAttr sets Chrome to run in its own process group so it isn't
// killed when the browser CLI process exits or receives a terminal signal.
func setSysProcAttr(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

// configureDetachedDaemon prepares cmd to run as a background daemon in its own
// session (setsid). Detaching from the launching shell's session is what makes
// `browser start --detach` survive one-shot agent shells — unlike `nohup … &`,
// which is still reaped when the launching shell tears down.
func configureDetachedDaemon(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
}

// terminateGroup sends SIGTERM to an entire process group (negative pid), so
// Chrome's helper/renderer children are reaped too — not just the leader.
func terminateGroup(pgid int) error {
	return syscall.Kill(-pgid, syscall.SIGTERM)
}

// killGroup sends SIGKILL to an entire process group.
func killGroup(pgid int) error {
	return syscall.Kill(-pgid, syscall.SIGKILL)
}

// profilePIDs lists the processes started with --user-data-dir equal to
// profilePath, read from every process's argv (ps) and compared exactly, not as
// a substring: another session's profile that merely starts with the same
// characters is not this one. Best-effort: a ps failure means none.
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

// reapByProfile force-terminates the processes whose --user-data-dir is exactly
// profilePath. This catches orphans the recorded session id can't address,
// including the no-session-file case and macOS PID reuse where the recorded id
// missed the real browser. It signals only the pids it found, so a session on a
// profile whose path shares a prefix with this one is left alone. Returns true
// if it signalled at least one process.
func reapByProfile(profilePath string) bool {
	pids := profilePIDs(profilePath)
	if len(pids) == 0 {
		return false
	}
	for _, pid := range pids {
		_ = syscall.Kill(pid, syscall.SIGTERM)
	}
	time.Sleep(700 * time.Millisecond)
	// Re-list rather than reuse pids: one may have exited and its number been reused.
	for _, pid := range profilePIDs(profilePath) {
		_ = syscall.Kill(pid, syscall.SIGKILL)
	}
	return true
}

// profileProcessAlive reports whether any process is running with
// --user-data-dir equal to profilePath.
func profileProcessAlive(profilePath string) bool {
	return len(profilePIDs(profilePath)) > 0
}
