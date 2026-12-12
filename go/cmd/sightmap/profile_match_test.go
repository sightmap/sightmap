package main

import (
	"reflect"
	"testing"
)

func TestArgsUseProfile(t *testing.T) {
	const todo = "/home/u/.sightmap/profiles/todo"
	cases := []struct {
		name, args, profile string
		want                bool
	}{
		{"exact, last arg", "chrome --remote-debugging-port=1 --user-data-dir=" + todo, todo, true},
		{"exact, followed by another flag", "chrome --user-data-dir=" + todo + " --no-first-run", todo, true},
		{"trailing slash on the flag value", "chrome --user-data-dir=" + todo + "/ --x", todo, true},
		{"trailing slash on the profile", "chrome --user-data-dir=" + todo + " --x", todo + "/", true},
		{"profile that extends this one with a suffix", "chrome --user-data-dir=" + todo + "-next --x", todo, false},
		{"profile that extends this one with a subdirectory", "chrome --user-data-dir=" + todo + "/Default --x", todo, false},
		{"profile that extends this one at the end of the line", "chrome --user-data-dir=" + todo + "-next", todo, false},
		{"this profile is a prefix of the other, other asked", "chrome --user-data-dir=" + todo, todo + "-next", false},
		{"path only appears in another flag", "chrome --crash-dumps-dir=" + todo + " --x", todo, false},
		{"path appears as a plain argument", "tail -f " + todo + "/log", todo, false},
		{"flag glued to another token", "chrome x--user-data-dir=" + todo, todo, false},
		{"second occurrence matches", "chrome --user-data-dir=" + todo + "-next --user-data-dir=" + todo, todo, true},
		{"regex metacharacters are literal", "chrome --user-data-dir=/p/a.b --x", "/p/a.b", true},
		{"a dot is not a wildcard", "chrome --user-data-dir=/p/aXb --x", "/p/a.b", false},
		{"a plus is not a quantifier", "chrome --user-data-dir=/p/aab --x", "/p/a+b", false},
		{"a paren path is literal", "chrome --user-data-dir=/p/(x) --x", "/p/(x)", true},
		{"a path with spaces", "chrome --user-data-dir=/p/My Profile --x", "/p/My Profile", true},
		{"empty profile matches nothing", "chrome --user-data-dir= --x", "", false},
		{"root matches nothing", "chrome --user-data-dir=/ --x", "/", false},
	}
	for _, c := range cases {
		if got := argsUseProfile(c.args, c.profile); got != c.want {
			t.Errorf("%s: argsUseProfile(%q, %q) = %v, want %v", c.name, c.args, c.profile, got, c.want)
		}
	}
}

func TestPidsUsingProfile(t *testing.T) {
	out := `    1 /sbin/launchd
  100 /chrome --remote-debugging-port=1 --user-data-dir=/p/todo --no-first-run
  101 /chrome helper --user-data-dir=/p/todo --type=renderer
  200 /chrome --user-data-dir=/p/todo-next --no-first-run
  201 /chrome helper --user-data-dir=/p/todo-next --type=renderer
  300 pkill -f /p/todo
garbage line
`
	procs := parsePS(out)
	if len(procs) != 6 {
		t.Fatalf("parsePS read %d processes, want 6: %+v", len(procs), procs)
	}
	if got, want := pidsUsingProfile(procs, "/p/todo", 101), []int{100}; !reflect.DeepEqual(got, want) {
		t.Errorf("todo (excluding self 101) = %v, want %v", got, want)
	}
	if got, want := pidsUsingProfile(procs, "/p/todo-next", 0), []int{200, 201}; !reflect.DeepEqual(got, want) {
		t.Errorf("todo-next = %v, want %v", got, want)
	}
}
