package main

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"
)

// A tracker with an input that saves on change (one PATCH per edit, none when
// the value did not change), a button that posts, and a link to a second page.
const requestFixture = `<!doctype html><title>t</title><body>
<input data-component="TitleField" id="title" value="first">
<button data-component="Archive" id="archive">Archive</button>
<a data-component="NextLink" href="/second">next</a>
<script>
let saved = document.getElementById('title').value;
document.getElementById('title').addEventListener('change', e => {
  if (e.target.value === saved) return;
  saved = e.target.value;
  fetch('/api/issues/WEB-1', {method: 'PATCH', headers: {'Content-Type': 'application/json'},
    body: JSON.stringify({title: saved, meta: {source: 'inline'}})});
});
document.getElementById('archive').addEventListener('click', () => fetch('/api/issues/WEB-1/archive', {method: 'POST'}));
</script></body>`

func requestSite() (http.Handler, *sync.Mutex, *[]string) {
	var mu sync.Mutex
	var seen []string
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			b, _ := io.ReadAll(r.Body)
			mu.Lock()
			seen = append(seen, r.Method+" "+r.URL.Path+" "+string(b))
			mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{}`)
			return
		}
		if r.URL.Path == "/__probe" {
			w.WriteHeader(204)
			return
		}
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, requestFixture)
	}), &mu, &seen
}

// `network list` against a real page: what the page sent, told apart by method and path, and
// bounded by the page load.
func TestNetworkListRealPage(t *testing.T) {
	site, _, _ := requestSite()
	s := newE2ESession(t, site, corpusOf("TitleField", "Archive", "NextLink"))
	s.withDaemon()
	s.navigate("/")

	list := func(args ...string) string {
		t.Helper()
		out, _, err := s.run(runNetworkListForTab, append(args, "--tab", s.tab)...)
		if err != nil {
			t.Fatalf("network list %v: %v", args, err)
		}
		return out
	}
	// listed polls: the request is sent after the action returns.
	listed := func(want string, args ...string) string {
		t.Helper()
		deadline := time.Now().Add(3 * time.Second)
		for {
			out := list(args...)
			if strings.Contains(out, want) {
				return out
			}
			if time.Now().After(deadline) {
				t.Fatalf("network list %v never showed %q; last:\n%s", args, want, out)
			}
			time.Sleep(100 * time.Millisecond)
		}
	}

	if out := list("--method", "PATCH", "--path", "/api/issues/*"); strings.Contains(out, "PATCH http://") {
		t.Errorf("a PATCH before any edit:\n%s", out)
	}
	if _, _, err := s.run(runFill, "TitleField", "second"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.run(runKeyPress, "Tab"); err != nil { // blur: the change event
		t.Fatal(err)
	}
	listed("PATCH http://", "--method", "PATCH", "--path", "/api/issues/*")
	if _, _, err := s.run(runClick, "Archive"); err != nil {
		t.Fatal(err)
	}
	out := listed("POST http://", "--method", "POST", "--path", "/api/*/archive")
	if strings.Contains(out, "PATCH") {
		t.Errorf("--method POST listed a PATCH:\n%s", out)
	}

	// The buffer is not cleared by a reload; the window is the page load.
	s.navigate("/")
	if out := list("--method", "PATCH", "--since", "navigate"); strings.Contains(out, "PATCH http://") {
		t.Errorf("--since navigate kept the previous page's write:\n%s", out)
	}
	if out := list("--method", "PATCH", "--path", "/api/issues/*"); !strings.Contains(out, "PATCH http://") {
		t.Errorf("the unbounded read lost the earlier write:\n%s", out)
	}
}

// runNetworkListForTab is `network list` taking the session flags the e2e
// harness appends (--addr, which it does not use).
func runNetworkListForTab(args []string) error {
	var rest []string
	for i := 0; i < len(args); i++ {
		if args[i] == "--addr" {
			i++
			continue
		}
		rest = append(rest, args[i])
	}
	return runNetworkList(rest)
}
