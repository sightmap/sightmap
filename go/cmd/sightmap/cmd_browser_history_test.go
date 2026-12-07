package main

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
)

const historyFixture = `<!doctype html><title>page</title><body>
<h1 data-component="Where" id="where"></h1>
<button data-component="Push" onclick="history.pushState({}, '', '/pushed'); render()">push</button>
<button data-component="Replace" onclick="history.replaceState({}, '', '/replaced'); render()">replace</button>
<script>
function render() { document.getElementById('where').textContent = location.pathname }
addEventListener('popstate', render); render();
</script></body>`

func historySite() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, historyFixture)
	})
}

func TestBackForwardRealPage(t *testing.T) {
	s := newE2ESession(t, historySite(), corpusOf("Where", "Push", "Replace"))
	pathIs := func(want string) {
		t.Helper()
		if _, _, err := s.run(runExpect, "--url", want, "--timeout-ms", "1"); err != nil {
			t.Errorf("want url %s: %v", want, err)
		}
	}
	// Entries: /, /a (a full page load), /pushed (same document).
	s.navigate("/a")
	if _, _, err := s.run(runClick, "Push"); err != nil {
		t.Fatal(err)
	}
	pathIs("/pushed")

	// Back from a pushState entry is same-document: the page's own state follows.
	if _, stderr, err := s.run(runBack); err != nil || !strings.Contains(stderr, "went back to") {
		t.Fatalf("back: %v %q", err, stderr)
	}
	pathIs("/a")
	if _, _, err := s.run(runExpect, "Where", "--text", "/a", "--timeout-ms", "2000"); err != nil {
		t.Errorf("the page did not re-render after back: %v", err)
	}
	// Back again crosses a document boundary and must wait for the new document.
	if _, _, err := s.run(runBack, "--settle"); err != nil {
		t.Fatal(err)
	}
	pathIs("/")
	if _, _, err := s.run(runForward); err != nil {
		t.Fatal(err)
	}
	pathIs("/a")
	if _, _, err := s.run(runForward); err != nil {
		t.Fatal(err)
	}
	pathIs("/pushed")
	// No entry ahead: say so, do not hang.
	_, _, err := s.run(runForward)
	if err == nil || !strings.Contains(err.Error(), "nothing to go forward to") {
		t.Errorf("forward at the end = %v", err)
	}

	// URL-replace versus push, the check this exists for: after a replace, Back
	// skips the replaced entry and goes to where the user came from.
	s.navigate("/b")
	if _, _, err := s.run(runClick, "Replace"); err != nil {
		t.Fatal(err)
	}
	pathIs("/replaced")
	if _, _, err := s.run(runBack); err != nil {
		t.Fatal(err)
	}
	pathIs("/pushed") // the entry before /b, not "/b" itself
}

func TestBackForwardAreRunSteps(t *testing.T) {
	for _, name := range []string{"back", "forward"} {
		if runSteps[name] == nil {
			t.Errorf("%s is not a run step", name)
		}
		if !actionSteps[name] {
			t.Errorf("%s does not start a --since step window", name)
		}
	}
	s := newE2ESession(t, historySite(), corpusOf("Where", "Push", "Replace"))
	s.navigate("/a")
	f := t.TempDir() + "/j.steps"
	if err := writeFile(f, "navigate /b --settle\nback --settle\nexpect --url /a\nforward\nexpect --url /b\nexpect Where --text /b\n"); err != nil {
		t.Fatal(err)
	}
	if _, stderr, err := s.run(runRun, f); err != nil {
		t.Fatalf("run: %v\n%s", err, stderr)
	}
}
