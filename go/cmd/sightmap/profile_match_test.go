package main

import (
	"encoding/binary"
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

func TestArgvUsesProfile(t *testing.T) {
	const todo = "/tmp/todo"
	cases := []struct {
		name    string
		argv    []string
		profile string
		want    bool
	}{
		{"equals form", []string{"chrome", "--user-data-dir=" + todo, "--x"}, todo, true},
		{"separate form", []string{"chrome", "--user-data-dir", todo, "--x"}, todo, true},
		{"separate form, last argument is the flag", []string{"chrome", "--user-data-dir"}, todo, false},
		{"trailing slash on the flag value", []string{"chrome", "--user-data-dir=" + todo + "/"}, todo, true},
		{"trailing slash on the profile", []string{"chrome", "--user-data-dir=" + todo}, todo + "/", true},
		{"suffix sibling", []string{"chrome", "--user-data-dir=" + todo + "-next"}, todo, false},
		{"space-prefixed sibling", []string{"chrome", "--user-data-dir=" + todo + " next"}, todo, false},
		{"space-prefixed sibling, separate form", []string{"chrome", "--user-data-dir", todo + " next"}, todo, false},
		{"space-prefixed sibling is itself matched", []string{"chrome", "--user-data-dir=" + todo + " next"}, todo + " next", true},
		{"the shorter profile is not matched by the longer ask", []string{"chrome", "--user-data-dir=" + todo}, todo + " next", false},
		{"a path with a space, whole argument", []string{"chrome", "--user-data-dir=/p/My Profile", "--x"}, "/p/My Profile", true},
		{"a path with a space, its first word is not it", []string{"chrome", "--user-data-dir=/p/My Profile", "--x"}, "/p/My", false},
		{"a path with a space, split across arguments", []string{"chrome", "--user-data-dir=/p/My", "Profile"}, "/p/My Profile", false},
		{"subdirectory", []string{"chrome", "--user-data-dir=" + todo + "/Default"}, todo, false},
		{"path only in another flag", []string{"chrome", "--crash-dumps-dir=" + todo}, todo, false},
		{"path as the value after another flag", []string{"chrome", "--other", todo}, todo, false},
		{"flag glued to another token", []string{"chrome", "x--user-data-dir=" + todo}, todo, false},
		{"second occurrence matches", []string{"chrome", "--user-data-dir=" + todo + "-next", "--user-data-dir=" + todo}, todo, true},
		{"regex metacharacters are literal", []string{"chrome", "--user-data-dir=/p/a.b"}, "/p/a.b", true},
		{"a dot is not a wildcard", []string{"chrome", "--user-data-dir=/p/aXb"}, "/p/a.b", false},
		{"empty profile matches nothing", []string{"chrome", "--user-data-dir="}, "", false},
		{"root matches nothing", []string{"chrome", "--user-data-dir=/"}, "/", false},
		{"no arguments", nil, todo, false},
	}
	for _, c := range cases {
		if got := argvUsesProfile(c.argv, c.profile); got != c.want {
			t.Errorf("%s: argvUsesProfile(%q, %q) = %v, want %v", c.name, c.argv, c.profile, got, c.want)
		}
	}
}

func TestPidsWithProfile(t *testing.T) {
	procs := []procArgv{
		{1, []string{"/sbin/init"}},
		{100, []string{"chrome", "--user-data-dir=/tmp/todo"}},
		{101, []string{"chrome", "--user-data-dir=/tmp/todo", "--type=renderer"}},
		{200, []string{"chrome", "--user-data-dir=/tmp/todo next"}},
		{300, nil},
	}
	if got, want := pidsWithProfile(procs, "/tmp/todo", 101), []int{100}; !reflect.DeepEqual(got, want) {
		t.Errorf("todo (excluding self 101) = %v, want %v", got, want)
	}
	if got, want := pidsWithProfile(procs, "/tmp/todo next", 0), []int{200}; !reflect.DeepEqual(got, want) {
		t.Errorf("todo next = %v, want %v", got, want)
	}
}

func TestSplitCmdline(t *testing.T) {
	cases := []struct {
		in   string
		want []string
	}{
		{"", nil},
		{"chrome\x00--user-data-dir=/p/My Profile\x00", []string{"chrome", "--user-data-dir=/p/My Profile"}},
		{"chrome\x00--user-data-dir\x00/p/a b", []string{"chrome", "--user-data-dir", "/p/a b"}},
	}
	for _, c := range cases {
		if got := splitCmdline([]byte(c.in)); !reflect.DeepEqual(got, c.want) {
			t.Errorf("splitCmdline(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestParseProcArgs2(t *testing.T) {
	buf := func(argc int32, body string) []byte {
		b := binary.NativeEndian.AppendUint32(nil, uint32(argc))
		return append(b, body...)
	}
	// exec path, padding NULs, argv, then the environment, which is not read.
	full := buf(3, "/usr/bin/chrome\x00\x00\x00\x00chrome\x00--user-data-dir=/p/My Profile\x00--x\x00HOME=/h\x00\x00")
	want := []string{"chrome", "--user-data-dir=/p/My Profile", "--x"}
	if got := parseProcArgs2(full); !reflect.DeepEqual(got, want) {
		t.Errorf("parseProcArgs2 = %q, want %q", got, want)
	}
	if got := parseProcArgs2(buf(0, "/bin/x\x00\x00")); len(got) != 0 {
		t.Errorf("argc 0 = %q, want none", got)
	}
	if got := parseProcArgs2(buf(3, "/bin/x\x00\x00x\x00y\x00")); got != nil {
		t.Errorf("truncated buffer = %q, want nil", got)
	}
	if got := parseProcArgs2([]byte{1, 2}); got != nil {
		t.Errorf("short buffer = %q, want nil", got)
	}
}
