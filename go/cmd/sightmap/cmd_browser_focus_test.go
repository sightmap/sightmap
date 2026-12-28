package main

import (
	"strings"
	"testing"
)

// focus and blur are run steps that act on the page, like click and hover.
func TestFocusBlurAreRunSteps(t *testing.T) {
	for _, name := range []string{"focus", "blur"} {
		if runSteps[name] == nil {
			t.Errorf("%s is not a run step", name)
		}
		if !actionSteps[name] {
			t.Errorf("%s does not start a --since step window", name)
		}
	}
}

// The argument count is checked before any browser is reached.
func TestFocusBlurUsage(t *testing.T) {
	for name, tc := range map[string]struct {
		fn   func([]string) error
		args []string
	}{
		"focus without a target":     {runFocus, nil},
		"focus with two targets":     {runFocus, []string{"A", "B"}},
		"blur with two targets":      {runBlur, []string{"A", "B"}},
		"focus with an unknown flag": {runFocus, []string{"--nope", "A"}},
	} {
		if err := tc.fn(tc.args); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
	err := runFocus(nil)
	if err == nil || !strings.Contains(err.Error(), "usage: browser focus") {
		t.Errorf("runFocus(nil) = %v, want the usage line", err)
	}
}

const focusSite = `<!doctype html><title>focus</title><body>
<input data-component="Note" id="note">
<input data-component="Title" id="title">
<button data-component="Save" id="save">Save</button>
<button data-component="Off" id="off" disabled>Off</button>
</body>`

// Real Chrome: focus puts focus on the element, blur takes it off only when it
// has it, and with no target blurs whatever is focused.
func TestFocusAndBlur(t *testing.T) {
	s := newE2ESession(t, staticSite(focusSite), corpusOf("Note", "Title", "Save", "Off"))
	active := func() string {
		return strings.Trim(s.eval(`document.activeElement.id || document.activeElement.tagName`), `"`)
	}

	if got := active(); got != "BODY" {
		t.Fatalf("fresh page: active element = %q, want BODY", got)
	}

	// blur with nothing focused does nothing, and says so.
	if _, stderr, err := s.run(runBlur); err != nil || !strings.Contains(stderr, "nothing to blur") {
		t.Errorf("blur with nothing focused: err=%v stderr=%q", err, stderr)
	}

	if _, stderr, err := s.run(runFocus, "Note"); err != nil || !strings.Contains(stderr, "focused Note") {
		t.Fatalf("focus Note: err=%v stderr=%q", err, stderr)
	}
	if got := active(); got != "note" {
		t.Errorf("after focus Note: active element = %q, want note", got)
	}
	if _, stderr, err := s.run(runExpect, "Note", "--focused", "--timeout-ms", "2000"); err != nil {
		t.Errorf("expect Note --focused after focus: %v\n%s", err, stderr)
	}

	// Focus moves: the previous element loses it.
	if _, _, err := s.run(runFocus, "Title"); err != nil {
		t.Fatal(err)
	}
	if got := active(); got != "title" {
		t.Errorf("after focus Title: active element = %q, want title", got)
	}

	// Blurring an element that is not focused leaves the focused one alone.
	_, stderr, err := s.run(runBlur, "Note")
	if err != nil || !strings.Contains(stderr, "does not have focus") {
		t.Errorf("blur Note (not focused): err=%v stderr=%q", err, stderr)
	}
	if got := active(); got != "title" {
		t.Errorf("after a blur of an unfocused element: active element = %q, want title", got)
	}

	// Blurring the focused one leaves the body focused.
	if _, stderr, err := s.run(runBlur, "Title"); err != nil || !strings.Contains(stderr, "blurred Title") {
		t.Errorf("blur Title: err=%v stderr=%q", err, stderr)
	}
	if got := active(); got != "BODY" {
		t.Errorf("after blur Title: active element = %q, want BODY", got)
	}

	// No target: whatever is focused.
	if _, _, err := s.run(runFocus, "Save"); err != nil {
		t.Fatal(err)
	}
	if _, stderr, err := s.run(runBlur); err != nil || !strings.Contains(stderr, "blurred the focused element") {
		t.Errorf("blur with no target: err=%v stderr=%q", err, stderr)
	}
	if got := active(); got != "BODY" {
		t.Errorf("after blur with no target: active element = %q, want BODY", got)
	}

	// A target that cannot take focus (disabled) is an error too, and focus
	// stays where it was; the internal Focus used by keypress stays lenient.
	if _, _, err := s.run(runFocus, "Title"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.run(runFocus, "Off"); err == nil || !strings.Contains(err.Error(), "Off") || !strings.Contains(err.Error(), "could not take focus") {
		t.Errorf("focus of a disabled button: err=%v, want %q", err, "Off ... could not take focus")
	}
	if got := active(); got != "title" {
		t.Errorf("after a focus that did not land: active element = %q, want title", got)
	}

	// A target the page lacks is an error.
	if _, _, err := s.run(runFocus, "NoSuchThing"); err == nil {
		t.Error("focus of a missing component should fail")
	}
}
