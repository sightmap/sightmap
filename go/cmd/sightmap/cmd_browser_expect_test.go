package main

import (
	"strings"
	"testing"
)

const expectFixture = `<!doctype html><title>t</title><body>
<p data-component="Toast" id="toast" style="display:none">Reverted.</p>
<button data-component="Show" onclick="setTimeout(() => document.getElementById('toast').style.display = 'block', 300)">show</button>
<input data-component="Field" value="a">
<div data-component="Board" style="width:320px;height:40px">board</div>
<ul><li data-component="Item">one</li><li data-component="Item">two</li></ul>
</body>`

// What must hold goes in the query: the corpus's properties, and for the rest what the
// page shows of the component (visible, text, focused, value, the box).
func TestExpectQueryRealPage(t *testing.T) {
	s := newE2ESession(t, staticSite(expectFixture), corpusOf("Toast", "Show", "Field", "Board", "Item"))
	expect := func(ms string, args ...string) error {
		t.Helper()
		_, _, err := s.run(runExpect, append(args, "--timeout-ms", ms)...)
		return err
	}
	ok := func(args ...string) {
		t.Helper()
		if err := expect("2000", args...); err != nil {
			t.Errorf("expect %v: %v", args, err)
		}
	}
	ok("Toast[visible=false]")
	ok("Board[width>=300][width<=400]", "--for", "200")
	ok("Item", "--count", "2")
	ok("Item[text=two]")
	ok("Item[text*=o]", "--count", ">=2")
	ok("Toast", "--count", "1")
	ok("Toast[visible=true]", "--gone")

	// A wait for a later state: the toast shows 300 ms after the click.
	if _, _, err := s.run(runClick, "Show"); err != nil {
		t.Fatal(err)
	}
	ok("Toast[visible=true][text*=Reverted]")
	ok("Toast[visible=false]", "--gone")

	// Focus and a control's live value are read off the page.
	if err := expect("300", "Field[focused=true]"); err == nil {
		t.Error("Field[focused=true] held before anything focused it")
	}
	if _, _, err := s.run(runFocus, "Field"); err != nil {
		t.Fatal(err)
	}
	ok("Field[focused=true]")
	ok("Field[value=a]")
	if _, _, err := s.run(runFill, "Field", "typed"); err != nil {
		t.Fatal(err)
	}
	ok("Field[value=typed]")

	// A failure says what it wanted and what the page has, including why a query with a
	// predicate of the page's own found nothing.
	err := expect("300", "Item[text=three]")
	if err == nil {
		t.Fatal("an Item with text three was found")
	}
	for _, want := range []string{"want Item[text=three] present; saw 0 matches", "2 Item on the page", `text is "one", "two"`} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("failure %q lacks %q", err, want)
		}
	}
	if err := expect("300", "Item", "--count", "3"); err == nil || !strings.Contains(err.Error(), "saw 2 match(es)") {
		t.Errorf("count failure = %v", err)
	}
	// The flags that became predicates or reads are gone.
	for _, flag := range []string{"--prop", "--text", "--focused", "--request", "--console", "--storage", "--clipboard", "--title"} {
		if _, _, err := s.run(runExpect, "Toast", flag, "x"); err == nil || !strings.Contains(err.Error(), "flag provided but not defined") {
			t.Errorf("expect %s = %v; want the flag gone", flag, err)
		}
	}
}

func TestExpectUsage(t *testing.T) {
	for name, args := range map[string][]string{
		"nothing to wait for":     nil,
		"--count without a query": {"--count", "2"},
		"--gone without a query":  {"--gone"},
		"--gone with --count":     {"Row", "--gone", "--count", "0"},
		"two queries":             {"A", "B"},
		"for with not-before":     {"Row", "--for", "100", "--not-before", "100"},
		"a bad count":             {"Row", "--count", "many"},
		"a bad query":             {"Row["},
	} {
		if err := runExpect(args); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}
