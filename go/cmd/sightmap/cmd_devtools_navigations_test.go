package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/sightmap/sightmap/go/browser"
)

func TestNavigationFilterFromQuery(t *testing.T) {
	f, err := navigationFilterFromQuery(url.Values{})
	if err != nil || f.After != nil || f.SinceNavigation || f.Limit != 0 {
		t.Fatalf("empty query = %+v, %v; want no bounds", f, err)
	}
	f, err = navigationFilterFromQuery(url.Values{"tab": {"T1"}, "limit": {"5"}, "after": {"0"}, "since": {"navigate"}, "since_ts": {"1700000000000"}})
	if err != nil {
		t.Fatal(err)
	}
	if f.Tab != "T1" || f.Limit != 5 || f.After == nil || *f.After != 0 || !f.SinceNavigation || f.SinceTs != 1700000000000 {
		t.Errorf("filter = %+v (after %v)", f, f.After)
	}
	for _, q := range []url.Values{{"after": {"x"}}, {"after": {"-1"}}, {"since": {"start"}}} {
		if _, err := navigationFilterFromQuery(q); err == nil {
			t.Errorf("query %v was accepted", q)
		}
	}
}

func TestNavigationsEndpoint(t *testing.T) {
	var ptr atomic.Pointer[browser.Collector]
	mux := http.NewServeMux()
	registerDevtoolsHandlers(mux, &ptr, t.TempDir())

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/devtools/navigations", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("before the collector exists: %d, want 503", rec.Code)
	}

	ptr.Store(browser.NewCollector("unused"))
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/devtools/navigations?after=3&limit=2", nil))
	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != `{"dropped":0,"droppedInWindow":0,"entries":[]}` {
		t.Errorf("empty log = %d %q", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/devtools/navigations?after=soon", nil))
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "invalid after") {
		t.Errorf("bad cursor = %d %q, want 400 invalid after", rec.Code, rec.Body.String())
	}
}

func TestPrintNavigationsList(t *testing.T) {
	at := func(ms int64) string { return time.UnixMilli(ms).Format("15:04:05.000") }
	res := navigationsResult{Entries: []browser.Navigation{
		{Seq: 7, Tab: "TABONE000000", URL: "http://x/", Kind: browser.NavigationLoaded, Ts: 1700000000123},
		{Seq: 8, Tab: "TABONE000000", URL: "http://x/a#b", Kind: browser.NavigationTraversed, Ts: 1700000001456},
	}}
	var b bytes.Buffer
	printNavigationsList(&b, res)
	want := "[7] " + at(1700000000123) + " loaded    http://x/\n" +
		"[8] " + at(1700000001456) + " traversed http://x/a#b\n"
	if b.String() != want {
		t.Errorf("one tab:\n%s\nwant\n%s", b.String(), want)
	}

	res.Entries[1].Tab = "TABTWO111111"
	b.Reset()
	printNavigationsList(&b, res)
	if !strings.Contains(b.String(), "loaded    [TABONE00] http://x/") || !strings.Contains(b.String(), "traversed [TABTWO11] http://x/a#b") {
		t.Errorf("two tabs should name each: %s", b.String())
	}

	b.Reset()
	printNavigationsList(&b, navigationsResult{Entries: []browser.Navigation{}, Dropped: 4})
	if b.String() != "No navigations captured.\n(4 earlier navigation entries dropped — buffer overflowed)\n" {
		t.Errorf("empty with drops = %q", b.String())
	}
	b.Reset()
	printNavigationsList(&b, navigationsResult{Dropped: 4, DroppedInWindow: 2})
	if !strings.Contains(b.String(), "(2 navigation entries in this window were dropped") {
		t.Errorf("a window that lost entries = %q", b.String())
	}
}

func TestNavigationsListRejectsBadFlags(t *testing.T) {
	for _, args := range [][]string{
		{"list", "--since", "start"},
		{"list", "--after", "-2"},
		{"watch"},
		{},
	} {
		if err := runNavigations(args); err == nil {
			t.Errorf("navigations %v was accepted", args)
		}
	}
}

// A real Chrome and a daemon's devtools endpoint: the CLI reads what the page
// did, across the navigations that replace its document, from a cursor.
func TestNavigationsListRealPage(t *testing.T) {
	site := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprintf(w, `<!doctype html><title>%s</title><a id=next href="/second">next</a>`, r.URL.Path)
	})
	s := newE2ESession(t, site, corpusOf())
	s.withDaemon()
	s.navigate("/")

	list := func(args ...string) string {
		t.Helper()
		out, _, err := capture(func() error {
			return runNavigations(append([]string{"list", "--sightmap-dir", s.dir, "--tab", s.tab}, args...))
		})
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	// readAfter waits for n entries after seq, as a reader polling with a cursor
	// would, and returns them.
	readAfter := func(seq, n int) []browser.Navigation {
		t.Helper()
		deadline := time.Now().Add(10 * time.Second)
		for {
			var res navigationsResult
			if err := json.Unmarshal([]byte(list("--json", "--after", fmt.Sprint(seq))), &res); err != nil {
				t.Fatal(err)
			}
			if len(res.Entries) >= n || time.Now().After(deadline) {
				if res.DroppedInWindow != 0 {
					t.Errorf("the log dropped %d entries of the window", res.DroppedInWindow)
				}
				return res.Entries
			}
			time.Sleep(50 * time.Millisecond)
		}
	}
	// The log so far is the page the tab was on when the daemon attached, and the
	// navigate to the same URL that the session setup made, which replaced it.
	seq := 0
	start := readAfter(0, 2)
	if len(start) != 2 || start[0].Kind != browser.NavigationLoaded || start[1].Kind != browser.NavigationReplaced {
		t.Fatalf("the log before the test = %+v, want the page loaded, then replaced by a navigation to it", start)
	}
	seq = start[1].Seq

	// sameDocument is whether the navigation stayed in the document: the back
	// after the replaceState is between two entries of one document.
	steps := []struct {
		script, want string
		sameDocument bool
	}{
		{`setTimeout(() => document.getElementById('next').click(), 0); 0`, "loaded /second", false},
		{`history.pushState({}, '', '/pushed'); 0`, "pushed /pushed", true},
		{`history.replaceState({}, '', '/replaced'); 0`, "replaced /replaced", true},
		{`setTimeout(() => history.back(), 0); 0`, "traversed /second", true},
		{`setTimeout(() => location.reload(), 0); 0`, "reloaded /second", false},
	}
	for _, st := range steps {
		s.eval(st.script)
		entries := readAfter(seq, 1)
		if len(entries) != 1 {
			t.Fatalf("after %s the log gained %+v, want one entry: %s", st.script, entries, st.want)
		}
		e := entries[0]
		if got := string(e.Kind) + " " + strings.TrimPrefix(e.URL, s.site); got != st.want || e.Tab != s.tab || e.Seq != seq+1 || e.Ts == 0 || e.SameDocument != st.sameDocument {
			t.Errorf("after %s: %+v, want %s with sameDocument %v", st.script, e, st.want, st.sameDocument)
		}
		seq = e.Seq
	}

	// Plain output, one line per entry; --since navigate is the last document on.
	lines := strings.Split(strings.TrimSpace(list("--since", "navigate")), "\n")
	if len(lines) != 1 || !strings.HasSuffix(lines[0], " reloaded  "+s.site+"/second") || !strings.HasPrefix(lines[0], fmt.Sprintf("[%d] ", seq)) {
		t.Errorf("--since navigate = %q, want the reload alone", lines)
	}
	if lines = strings.Split(strings.TrimSpace(list("--limit", "2")), "\n"); len(lines) != 2 || !strings.Contains(lines[0], " traversed ") {
		t.Errorf("--limit 2 = %q, want the last two entries", lines)
	}

	// A back to the page before this one brings up another document: the same
	// traversed, with sameDocument false. --json says so in the field's own words,
	// for a new document as for the back within one above.
	s.eval(`setTimeout(() => history.back(), 0); 0`)
	back := readAfter(seq, 1)
	if len(back) != 1 || back[0].Kind != browser.NavigationTraversed || back[0].SameDocument || !strings.HasPrefix(back[0].URL, s.site) {
		t.Errorf("a back across documents = %+v, want traversed with sameDocument false", back)
	}
	raw := list("--json", "--after", fmt.Sprint(seq-2))
	for _, want := range []string{`"kind":"traversed","sameDocument":true`, `"kind":"reloaded","sameDocument":false`, `"kind":"traversed","sameDocument":false`} {
		if !strings.Contains(raw, want) {
			t.Errorf("--json = %s, want it to contain %s", raw, want)
		}
	}
}
