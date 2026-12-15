package main

import (
	"strings"
	"testing"
)

// The flag checks of drag --hold and --release run before any connection, so
// they need no browser.
func TestDragHoldReleaseFlags(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want string // a substring of the error
	}{
		{"release with a source", []string{"--release", "Card"}, "takes nothing else"},
		{"release with --hold", []string{"--release", "--hold"}, "takes nothing else"},
		{"release with --to", []string{"--release", "--to", "Col"}, "takes nothing else"},
		{"release with a delta", []string{"--release", "--delta-x", "5"}, "takes nothing else"},
		{"release with --steps", []string{"--release", "--steps", "3"}, "takes nothing else"},
		{"release with --from-offset", []string{"--release", "--from-offset", "4,4"}, "takes nothing else"},
		{"release with --to-position", []string{"--release", "--to-position", "above"}, "takes nothing else"},
		{"hold with --settle", []string{"Card", "--delta-x", "5", "--hold", "--settle"}, "--hold takes no --settle"},
	}
	for _, c := range cases {
		err := runDrag(c.args)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: runDrag(%v) = %v, want an error containing %q", c.name, c.args, err, c.want)
		}
	}
}
