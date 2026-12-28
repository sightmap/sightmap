//go:build !windows

package main

import (
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

// startFakeChrome starts a process whose command line carries
// --user-data-dir=profile, as a browser's does. It idles until killed.
func startFakeChrome(t *testing.T, profile string) *exec.Cmd {
	t.Helper()
	cmd := exec.Command("sh", "-c", "while :; do sleep 1; done", "fake-chrome", "--user-data-dir="+profile)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() { _ = cmd.Wait(); close(done) }()
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		<-done
	})
	return cmd
}

func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	for i := 0; i < 100; i++ {
		if cond() {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

func alive(pid int) bool { return syscall.Kill(pid, 0) == nil }

// Stopping the session for one profile must leave a session whose profile path
// merely begins with this one's alone (todo vs todo-next).
func TestReapByProfileLeavesPrefixSiblingAlone(t *testing.T) {
	base := filepath.Join(t.TempDir(), "profiles")
	todo, todoNext := filepath.Join(base, "todo"), filepath.Join(base, "todo-next")
	startFakeChrome(t, todo)
	b := startFakeChrome(t, todoNext)
	// A sibling whose path is this one plus " next". Only where argv is read
	// with its boundaries intact (not through ps) can it be told apart.
	var spaced *exec.Cmd
	if argvBoundariesKept {
		spaced = startFakeChrome(t, todo+" next")
	}

	waitFor(t, "the fake browsers to be listed", func() bool {
		return profileProcessAlive(todo) && profileProcessAlive(todoNext) &&
			(spaced == nil || profileProcessAlive(todo+" next"))
	})
	if !reapByProfile(todo) {
		t.Fatal("reapByProfile(todo) found nothing to reap")
	}
	waitFor(t, "todo's process to exit", func() bool { return !profileProcessAlive(todo) })

	if !profileProcessAlive(todoNext) || !alive(b.Process.Pid) {
		t.Fatal("reaping todo also killed the todo-next session")
	}
	if spaced != nil && (!profileProcessAlive(todo+" next") || !alive(spaced.Process.Pid)) {
		t.Fatal("reaping todo also killed the session on \"todo next\"")
	}
	if reapByProfile(todo) {
		t.Error("reapByProfile(todo) reported work when nothing is left")
	}
}

// A profile path with a space in it names exactly itself, and the shorter path
// that is its first word is not it.
func TestReapByProfilePathWithSpace(t *testing.T) {
	if !argvBoundariesKept {
		t.Skip("ps joins argv with spaces on this platform; see profilePIDs")
	}
	base := t.TempDir()
	short, spaced := filepath.Join(base, "My"), filepath.Join(base, "My Profile")
	startFakeChrome(t, short)
	b := startFakeChrome(t, spaced)
	waitFor(t, "both fake browsers to be listed", func() bool {
		return profileProcessAlive(short) && profileProcessAlive(spaced)
	})

	if !reapByProfile(short) {
		t.Fatal("reapByProfile(short) found nothing to reap")
	}
	waitFor(t, "the short profile's process to exit", func() bool { return !profileProcessAlive(short) })
	if !profileProcessAlive(spaced) || !alive(b.Process.Pid) {
		t.Fatal("reaping the short profile also killed the one with a space")
	}
	if !reapByProfile(spaced) {
		t.Fatal("reapByProfile(spaced) found nothing to reap")
	}
	waitFor(t, "the spaced profile's process to exit", func() bool { return !profileProcessAlive(spaced) })
}

// A profile path with regex metacharacters names exactly itself.
func TestReapByProfileMetacharactersAreLiteral(t *testing.T) {
	base := t.TempDir()
	dotted, lookalike := filepath.Join(base, "a.b"), filepath.Join(base, "aXb")
	startFakeChrome(t, dotted)
	other := startFakeChrome(t, lookalike)
	waitFor(t, "both fake browsers to be listed", func() bool {
		return profileProcessAlive(dotted) && profileProcessAlive(lookalike)
	})

	reapByProfile(dotted)
	waitFor(t, "a.b's process to exit", func() bool { return !profileProcessAlive(dotted) })
	if !alive(other.Process.Pid) {
		t.Fatal("reaping a.b also killed aXb")
	}
}
