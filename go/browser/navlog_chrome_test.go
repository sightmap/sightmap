package browser

import (
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"
)

// TestCollector_NavigationLog_Chrome drives a real Chrome tab through every way
// a page can navigate and checks the log says how each one got there.
//
// Opt-in: SIGHTMAP_CHROME_E2E=1 (uses FindChrome, or SIGHTMAP_CHROME).
func TestCollector_NavigationLog_Chrome(t *testing.T) {
	ctx, addr := chromeBrowser(t)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		switch r.URL.Path {
		case "/redir":
			http.Redirect(w, r, "/b", http.StatusFound)
		case "/e":
			// A page that redirects with replaceState as soon as it runs.
			fmt.Fprint(w, `<!doctype html><script>history.replaceState(null, '', '/home')</script>e`)
		default:
			fmt.Fprintf(w, `<!doctype html><title>%s</title><a id=link href="/b">b</a><a id=self href="%s">self</a>`+
				`<form method=post action="/post"><button id=submit>go</button></form>`, r.URL.Path, r.URL.Path)
		}
	}))
	t.Cleanup(srv.Close)
	_, port, _ := net.SplitHostPort(srv.Listener.Addr().String())
	otherSite := "http://localhost:" + port

	c := NewCollector(addr)
	c.Start()
	t.Cleanup(c.Stop)
	if err := c.SyncTabs(ctx); err != nil {
		t.Fatal(err)
	}
	tabs, err := ListTabs(ctx, addr)
	if err != nil || len(tabs) != 1 {
		t.Fatalf("tabs = %v, %v; want the browser's one", tabs, err)
	}
	tab := tabs[0].TargetID
	driver, err := ConnectTab(ctx, addr, tab)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { driver.Close() })

	// logged is what the log holds for tab, as "kind path". A replaced or
	// traversed entry can be in the same document or in a new one, so it says
	// which ("same-document", "new-document"); a push is always in the same
	// document, a load and a reload in a new one, which the test checks at the end.
	const sameDocument, newDocument = " same-document", " new-document"
	logged := func(tab string) []string {
		entries, _ := c.Navigations(NavigationFilter{Tab: tab})
		out := make([]string, len(entries))
		for i, e := range entries {
			out[i] = string(e.Kind) + " " + strings.TrimPrefix(strings.TrimPrefix(e.URL, srv.URL), otherSite)
			if e.Kind == NavigationReplaced || e.Kind == NavigationTraversed {
				out[i] += map[bool]string{true: sameDocument, false: newDocument}[e.SameDocument]
			}
		}
		return out
	}
	// step does something to the tab and expects exactly these new entries.
	var expected []string
	step := func(name string, do func() error, wantNew ...string) {
		t.Helper()
		if err := do(); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		expected = append(expected, wantNew...)
		deadline := time.Now().Add(10 * time.Second)
		for len(logged(tab)) < len(expected) && time.Now().Before(deadline) {
			time.Sleep(20 * time.Millisecond)
		}
		time.Sleep(150 * time.Millisecond) // anything extra would be in by now
		if got := logged(tab); !slices.Equal(got, expected) {
			t.Fatalf("after %s the log is\n  %q\nwant\n  %q", name, got, expected)
		}
	}
	navigate := func(url string) func() error {
		return func() error { return NavigateAndWait(ctx, driver, url) }
	}
	// script runs js in the page from a timer, so a navigation it starts cannot
	// cut its own evaluation short.
	script := func(js string) func() error {
		return func() error {
			_, err := EvalJSON(ctx, driver, "setTimeout(() => {"+js+"}, 0); 0")
			return err
		}
	}

	step("navigate", navigate(srv.URL+"/"), "loaded /")
	step("a link click", script(`document.getElementById('link').click()`), "loaded /b")
	step("pushState", script(`history.pushState({}, '', '/p1')`), "pushed /p1")
	step("replaceState", script(`history.replaceState({}, '', '/r1')`), "replaced /r1 same-document")
	step("location.hash", script(`location.hash = '#h'`), "pushed /r1#h")
	step("location.replace of a fragment", script(`location.replace('#h2')`), "replaced /r1#h2 same-document")
	step("history.back within the document", script(`history.back()`), "traversed /r1 same-document")
	step("history.forward", script(`history.forward()`), "traversed /r1#h2 same-document")
	step("history.go to another document", script(`history.go(-3)`), "traversed / new-document")
	step("location.reload", script(`location.reload()`), "reloaded /")
	step("a page that replaceStates as it loads", script(`location.assign('/e')`), "loaded /e", "replaced /home same-document")
	step("two pushes and a replace in one task",
		script(`history.pushState({}, '', '/d1'); history.pushState({}, '', '/d2'); history.replaceState({}, '', '/d3')`),
		"pushed /d1", "pushed /d2", "replaced /d3 same-document")
	step("a router that saves its scroll position, then pushes",
		script(`history.replaceState({scroll: 120}, '', location.href); history.pushState({}, '', '/e1')`),
		"replaced /d3 same-document", "pushed /e1")
	step("location.replace of another document", script(`location.replace('/c')`), "replaced /c new-document")
	step("a form submit", script(`document.getElementById('submit').click()`), "loaded /post")
	step("a server redirect", script(`location.assign('/redir')`), "loaded /b")
	step("browser navigate to the same URL", navigate(srv.URL+"/b"), "replaced /b new-document")
	step("a fragment in the URL", navigate(srv.URL+"/frag#s"), "loaded /frag#s")
	step("another site", navigate(otherSite+"/x"), "loaded /x")
	step("a page that fails to load", navigate("http://127.0.0.1:1/down"), "loaded http://127.0.0.1:1/down")
	step("navigate after the failure", navigate(srv.URL+"/nav"), "loaded /nav")
	// A page that handles its own navigations (the Navigation API's intercept)
	// stays in its document for them.
	step("Navigation API push", script(`
		navigation.addEventListener('navigate', e => e.intercept());
		navigation.navigate('/n1')`), "pushed /n1")
	step("Navigation API replace", script(`navigation.navigate('/n2', {history: 'replace'})`), "replaced /n2 same-document")

	// Back and forward say whether they stayed in the document: across documents
	// they did not, between entries of one they did. A link to the page's own URL
	// is replaced, and a new document.
	step("navigate to a page with a link to itself", navigate(srv.URL+"/s1"), "loaded /s1")
	step("a link click to the page's own URL", script(`document.getElementById('self').click()`), "replaced /s1 new-document")
	step("a link click", script(`document.getElementById('link').click()`), "loaded /b")
	step("history.back across documents", script(`history.back()`), "traversed /s1 new-document")
	step("history.forward across documents", script(`history.forward()`), "traversed /b new-document")
	step("two pushStates in one task", script(`history.pushState({}, '', '/q1'); history.pushState({}, '', '/q2')`), "pushed /q1", "pushed /q2")
	step("history.back between the pushed entries", script(`history.back()`), "traversed /q1 same-document")
	step("history.forward between the pushed entries", script(`history.forward()`), "traversed /q2 same-document")
	step("a link click from a pushed entry", script(`document.getElementById('link').click()`), "loaded /b")
	step("history.back to an entry a pushState made in a document the tab left", script(`history.back()`), "traversed /q2 new-document")

	// The log holds the whole session, numbered in order, and reads after a cursor.
	all, drops := c.Navigations(NavigationFilter{})
	if drops.Total != 0 {
		t.Errorf("dropped %d entries", drops.Total)
	}
	for i, e := range all {
		if e.Seq != i+1 || e.Tab != tab || e.Ts == 0 {
			t.Fatalf("entry %d = %+v, want seq %d of tab %s with a time", i, e, i+1, tab)
		}
	}
	// A load and a reload are new documents, a push is in the same one; a
	// replaced or traversed entry was checked with each step above.
	for _, e := range all {
		if wantSame := e.Kind == NavigationPushed; (e.Kind == NavigationLoaded || e.Kind == NavigationReloaded || e.Kind == NavigationPushed) && e.SameDocument != wantSame {
			t.Errorf("%s %s has sameDocument %v, want %v", e.Kind, e.URL, e.SameDocument, wantSame)
		}
	}
	last := all[len(all)-1].Seq
	if rest, _ := c.Navigations(NavigationFilter{After: &last}); len(rest) != 0 {
		t.Errorf("entries after the newest: %v", rest)
	}

	// A second tab has its own entries and the same numbering. Its first page is
	// read off its history when the collector attaches.
	second, conn2, err := CreateTab(ctx, addr, srv.URL+"/tab2")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn2.Close() })
	if err := c.SyncTabs(ctx); err != nil {
		t.Fatal(err)
	}
	if got := logged(second); !slices.Equal(got, []string{"loaded /tab2"}) {
		t.Errorf("a new tab's log is %q, want its page as loaded", got)
	}
	newer, _ := c.Navigations(NavigationFilter{After: &last})
	if len(newer) != 1 || newer[0].Seq != last+1 || newer[0].Tab != second {
		t.Errorf("entries after the first tab's last = %+v, want the second tab's", newer)
	}
	if got := logged(tab); len(got) != len(expected) {
		t.Errorf("the first tab gained entries from the second: %q", got)
	}
}
