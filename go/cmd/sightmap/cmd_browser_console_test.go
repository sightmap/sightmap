package main

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/sightmap/sightmap/go/sightmap"
)

func TestConsoleQuery(t *testing.T) {
	win := url.Values{"since": {"navigate"}}
	for level, want := range map[string]url.Values{
		"error": {"since": {"navigate"}, "errors": {"1"}},
		"warn":  {"since": {"navigate"}, "level": {"warn"}},
		"any":   {"since": {"navigate"}},
	} {
		got, err := consoleQuery(win, level)
		if err != nil || got.Encode() != want.Encode() {
			t.Errorf("consoleQuery(%q) = %v, %v; want %v", level, got, err, want)
		}
	}
	if win.Get("errors") != "" || win.Get("level") != "" {
		t.Error("consoleQuery changed the window it was given")
	}
	if _, err := consoleQuery(win, "fatal"); err == nil {
		t.Error("an unknown level was accepted")
	}
}

func TestConsoleCondition(t *testing.T) {
	st := &pageState{Console: []sightmap.Message{
		{Level: "error", Text: "Failed to load /api/x"},
		{Level: "exception", Text: "TypeError: x is not a function"},
	}}
	cases := []struct {
		name  string
		texts []string
		count string
		ok    bool
		desc  string
	}{
		{"any error", nil, "", true, "a console error since navigate"},
		{"none (fails)", nil, "0", false, "no console error since navigate"},
		{"exactly two", nil, "2", true, ""},
		{"text matches one", []string{"Failed"}, "1", true, ""},
		{"text matches none", []string{"nope"}, "", false, ""},
		{"all texts must be in the message", []string{"Failed", "/api"}, "1", true, ""},
		{"at most one", nil, "<=1", false, ""},
	}
	for _, c := range cases {
		cond, err := consoleCondition("error", c.texts, c.count, "")
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if got := cond.ok(st); got != c.ok {
			t.Errorf("%s: ok = %v, want %v (saw %s)", c.name, got, c.ok, cond.observed(st))
		}
		if c.desc != "" && cond.desc != c.desc {
			t.Errorf("%s: desc %q, want %q", c.name, cond.desc, c.desc)
		}
	}
	cond, _ := consoleCondition("error", []string{"Failed"}, "0", "run")
	obs := cond.observed(st)
	if !strings.Contains(obs, `1 matching: error "Failed to load /api/x"`) || !strings.HasSuffix(cond.desc, "since run") {
		t.Errorf("desc %q, observed %q", cond.desc, obs)
	}
	// With no match, say what else the window holds.
	cond, _ = consoleCondition("error", []string{"nope"}, "", "")
	if obs := cond.observed(st); !strings.Contains(obs, "0 matching (2 other error in the window:") {
		t.Errorf("observed = %q", obs)
	}
	st.ConsoleDropped = 4
	if obs := cond.observed(st); !strings.Contains(obs, "4 earlier entries") {
		t.Errorf("observed = %q", obs)
	}
	if _, err := consoleCondition("error", nil, "many", ""); err == nil {
		t.Error("a bad --count was accepted")
	}
}

func TestSinceRun(t *testing.T) {
	old := runStart
	defer func() { runStart = old }()
	runStart = time.Time{}
	if _, err := sinceQuery("run"); err == nil {
		t.Error("--since run outside a run script was accepted")
	}
}

const consoleFixture = `<!doctype html><title>t</title><body>
<button data-component="Warn" onclick="console.warn('deprecated: use v2')">warn</button>
<button data-component="Err" onclick="console.error('Failed to save', 42)">err</button>
<button data-component="Throw" onclick="setTimeout(() => { throw new Error('render exploded') })">throw</button>
<script>console.log('booted')</script></body>`

func TestExpectConsoleRealPage(t *testing.T) {
	s := newE2ESession(t, staticSite(consoleFixture), corpusOf("Warn", "Err", "Throw"))
	s.withDaemon()
	s.navigate("/")
	expect := func(ms string, args ...string) error {
		t.Helper()
		_, _, err := s.run(runExpect, append(args, "--timeout-ms", ms)...)
		return err
	}
	click := func(q string) {
		t.Helper()
		if _, _, err := s.run(runClick, q); err != nil {
			t.Fatal(err)
		}
	}
	// A quiet page: no errors, and the boot log is there at its level.
	if err := expect("500", "--console", "error", "--count", "0", "--for", "300"); err != nil {
		t.Errorf("no errors yet: %v", err)
	}
	if err := expect("2000", "--console", "log", "--console-text", "booted", "--count", "1"); err != nil {
		t.Errorf("boot log: %v", err)
	}
	click("Warn")
	if err := expect("2000", "--console", "warn", "--console-text", "deprecated", "--count", "1"); err != nil {
		t.Errorf("warn: %v", err)
	}
	if err := expect("300", "--console", "error", "--count", "0"); err != nil {
		t.Errorf("a warning counted as an error: %v", err)
	}
	click("Err")
	if err := expect("2000", "--console", "error", "--console-text", "Failed to save 42", "--count", "1"); err != nil {
		t.Errorf("error with two arguments: %v", err)
	}
	// An uncaught exception is an error too.
	click("Throw")
	if err := expect("2000", "--console", "error", "--console-text", "render exploded", "--count", "1"); err != nil {
		t.Errorf("exception: %v", err)
	}
	// "No errors" fails with the message it found.
	err := expect("400", "--console", "error", "--count", "0")
	if err == nil {
		t.Fatal("--count 0 held with errors in the window")
	}
	for _, want := range []string{"want no console error since navigate", "2 matching", "Failed to save 42", "render exploded"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("failure %q lacks %q", err, want)
		}
	}
	// The window is the page load: a reload forgets them.
	s.navigate("/")
	if err := expect("500", "--console", "error", "--count", "0", "--for", "300"); err != nil {
		t.Errorf("a reload kept the old errors in the window: %v", err)
	}
	// --since run covers a whole script, step by step.
	f := t.TempDir() + "/j.steps"
	script := "expect --console error --count 0 --since run\nclick Warn\nexpect --console error --count 0 --since run\nclick Err\nexpect --console error --console-text 'Failed to save' --since run\nexpect --console error --count 0 --since step\n"
	if err := writeFile(f, script); err != nil {
		t.Fatal(err)
	}
	// ...the last step is in a window that began with `click Err`, so it sees that error.
	_, _, err = s.run(runRun, f)
	if err == nil || !strings.Contains(err.Error(), "step 6") {
		t.Errorf("run = %v; want the last step to fail on the error its own window holds", err)
	}
}
