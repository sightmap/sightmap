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
		{"any error", nil, "", true, "a console error message since navigate"},
		{"none (fails)", nil, "0", false, "no console error messages since navigate"},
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
	if obs := cond.observed(st); !strings.Contains(obs, "0 matching (2 other messages in the window:") {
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
	for _, want := range []string{"want no console error messages since navigate", "2 matching", "Failed to save 42", "render exploded"} {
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

// The condition reads as a sentence: the noun first, then what it contains, with
// the same shape for every level.
func TestConsoleConditionWording(t *testing.T) {
	cases := []struct {
		level string
		texts []string
		count string
		want  string
	}{
		{"error", nil, "", "a console error message since navigate"},
		{"error", nil, "0", "no console error messages since navigate"},
		{"any", nil, "3", "3 console messages since navigate"},
		{"any", nil, ">=2", ">=2 console messages since navigate"},
		{"any", []string{"saved"}, "3", "3 console messages containing \"saved\" since navigate"},
		{"warn", []string{"deprecated"}, "", "a console warn message containing \"deprecated\" since navigate"},
		{"any", nil, "", "a console message since navigate"},
		{"any", []string{"a", "b"}, "0", "no console messages containing \"a\" and \"b\" since navigate"},
		{"log", []string{"x"}, "<=1", "<=1 console log messages containing \"x\" since navigate"},
	}
	for _, c := range cases {
		cond, err := consoleCondition(c.level, c.texts, c.count, "")
		if err != nil {
			t.Fatal(err)
		}
		if cond.desc != c.want {
			t.Errorf("%s %v count %q: desc = %q, want %q", c.level, c.texts, c.count, cond.desc, c.want)
		}
	}
	// The "other messages" note is the same for every level.
	st := &pageState{Console: []sightmap.Message{{Level: "log", Text: "hello"}, {Level: "log", Text: "world"}}}
	for _, level := range []string{"any", "log", "warn"} {
		cond, _ := consoleCondition(level, []string{"zzz"}, "", "")
		if obs := cond.observed(st); !strings.Contains(obs, "(2 other messages in the window:") {
			t.Errorf("%s: observed = %q", level, obs)
		}
	}
}

// A window the console ring dropped messages from cannot prove that something did
// not happen: none, an exact count and at-most fail as inconclusive, while a
// count the retained messages already prove still passes.
func TestConsoleConditionTruncatedWindow(t *testing.T) {
	boom := sightmap.Message{Level: "error", Text: "boom"}
	cases := []struct {
		name  string
		msgs  []sightmap.Message
		lost  int
		count string
		ok    bool
		saw   string
	}{
		{"none, nothing lost", nil, 0, "0", true, ""},
		{"none, but the window lost messages", nil, 2, "0", false, "inconclusive: the buffer dropped 2 messages from the window"},
		{"exactly one, some lost", []sightmap.Message{boom}, 1, "1", false, "inconclusive"},
		{"at most one, some lost", []sightmap.Message{boom}, 1, "<=1", false, "inconclusive"},
		{"at most one, nothing lost", []sightmap.Message{boom}, 0, "<=1", true, ""},
		{"at least one, found, some lost", []sightmap.Message{boom}, 3, ">=1", true, ""},
		{"default, found, some lost", []sightmap.Message{boom}, 3, "", true, ""},
		{"at least one, none found, some lost", nil, 3, ">=1", false, ""},
		{"one found, none wanted, some lost", []sightmap.Message{boom}, 3, "0", false, ""},
	}
	for _, c := range cases {
		cond, err := consoleCondition("error", nil, c.count, "run")
		if err != nil {
			t.Fatal(err)
		}
		st := &pageState{Console: c.msgs, ConsoleLost: c.lost, ConsoleDropped: c.lost}
		if got := cond.ok(st); got != c.ok {
			t.Errorf("%s: ok = %v, want %v (saw %s)", c.name, got, c.ok, cond.observed(st))
		}
		if c.saw != "" && !strings.Contains(cond.observed(st), c.saw) {
			t.Errorf("%s: observed %q lacks %q", c.name, cond.observed(st), c.saw)
		}
		if c.ok && strings.Contains(cond.observed(st), "inconclusive") {
			t.Errorf("%s: a passing condition says inconclusive", c.name)
		}
	}
}

// End to end: an error logged early, then enough later messages to push it out of
// the daemon's console ring. "No errors" must not pass over that window, while a
// check the retained messages prove still does.
func TestExpectConsoleTruncatedHistoryRealPage(t *testing.T) {
	const page = `<!doctype html><title>t</title><body>
<button data-component="Flood" onclick="flood(0)">flood</button>
<script>
// In batches across event-loop turns: one synchronous burst of 1200 messages
// overflows the collector's event subscription, which drops what it cannot
// hold, and the test would then wait for a message that never arrives.
function flood(from) {
  for (let i = from; i < from + 50 && i < 1200; i++) console.log('chatter ' + i);
  if (from + 50 < 1200) setTimeout(() => flood(from + 50), 5);
}
</script>
<script>console.error('early failure')</script></body>`
	s := newE2ESession(t, staticSite(page), corpusOf("Flood"))
	s.withDaemon()
	s.navigate("/")
	if _, _, err := s.run(runExpect, "--console", "error", "--console-text", "early failure", "--count", "1", "--timeout-ms", "3000"); err != nil {
		t.Fatalf("the early error is not seen before the flood: %v", err)
	}
	if _, _, err := s.run(runClick, "Flood"); err != nil {
		t.Fatal(err)
	}
	// Wait for the last message to land.
	// (>=1: an exact count over this window is itself inconclusive, which is the
	// rule under test.)
	if _, _, err := s.run(runExpect, "--console", "log", "--console-text", "chatter 1199", "--count", ">=1", "--timeout-ms", "5000"); err != nil {
		t.Fatalf("the flood did not arrive: %v", err)
	}
	// The early error has left the ring: a zero-count check cannot pass.
	_, _, err := s.run(runExpect, "--console", "error", "--count", "0", "--timeout-ms", "400")
	if err == nil {
		t.Fatal("--count 0 passed over a window whose error was evicted")
	}
	if !strings.Contains(err.Error(), "inconclusive: the buffer dropped") {
		t.Errorf("failure does not say it is inconclusive: %v", err)
	}
	// A check the retained messages prove still passes (at least one log).
	if _, _, err := s.run(runExpect, "--console", "log", "--count", ">=1", "--timeout-ms", "1000"); err != nil {
		t.Errorf(">=1 failed over a truncated window: %v", err)
	}
	// Warnings were never in the ring's drops, so a check about them is conclusive.
	if _, _, err := s.run(runExpect, "--console", "warn", "--count", "0", "--timeout-ms", "1000"); err != nil {
		t.Errorf("a zero-warning check was made inconclusive by dropped logs and an error: %v", err)
	}
}
