package browser

// Request interception against a real Chrome: the page's own fetch() meets a
// rule, and the page, the network log and the origin server are checked
// against what the rule should have done.
//
// Opt-in: SIGHTMAP_CHROME_E2E=1 (uses FindChrome, or SIGHTMAP_CHROME).

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

// icptApp is a tiny todo app: a page with a call() helper, and an API whose hits
// the test counts, so a stubbed request can be shown never to have reached it.
type icptApp struct {
	srv  *httptest.Server
	hits atomic.Int32 // requests the API served
}

const icptPage = `<!doctype html><html><body>page
<script>
// call() reports what the page itself saw: the status and body, or the failure.
window.call = async (method, path) => {
  const t0 = performance.now();
  try {
    const r = await fetch(path, {method});
    const body = await r.text();
    return {status: r.status, body, ms: Math.round(performance.now() - t0)};
  } catch (e) {
    return {error: String(e), ms: Math.round(performance.now() - t0)};
  }
};
</script></body></html>`

func newIcptApp(t *testing.T) *icptApp {
	t.Helper()
	app := &icptApp{}
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, icptPage)
	})
	mux.HandleFunc("/other", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, icptPage)
	})
	mux.HandleFunc("/api/todos", func(w http.ResponseWriter, r *http.Request) {
		app.hits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodPost {
			w.WriteHeader(http.StatusCreated)
			io.WriteString(w, `{"id":1,"title":"real"}`)
			return
		}
		io.WriteString(w, `[{"id":1,"title":"real"}]`)
	})
	app.srv = httptest.NewServer(mux)
	t.Cleanup(app.srv.Close)
	return app
}

type icptResult struct {
	Status int    `json:"status"`
	Body   string `json:"body"`
	Error  string `json:"error"`
	Ms     int    `json:"ms"`
}

// icptSession is a real Chrome with a collector attached to one tab on app.
type icptSession struct {
	t    *testing.T
	ctx  context.Context
	conn *CDPConn
	c    *Collector
	app  *icptApp
}

func newIcptSession(t *testing.T) *icptSession {
	t.Helper()
	ctx, addr := chromeBrowser(t)
	app := newIcptApp(t)
	// Open the tab by hand so the collector can be waited on for exactly it.
	var tabID string
	var conn *CDPConn
	for {
		if ctx.Err() != nil {
			t.Fatal("Chrome's CDP endpoint never came up")
		}
		id, cn, err := CreateTab(ctx, addr, "")
		if err == nil {
			tabID, conn = id, cn
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	t.Cleanup(func() { conn.Close() })

	c := NewCollector(addr)
	c.Start()
	t.Cleanup(c.Stop)
	s := &icptSession{t: t, ctx: ctx, conn: conn, c: c, app: app}
	s.waitFor(func() bool { _, ok := c.tabConns()[tabID]; return ok }, "collector attached to the tab")

	if err := NavigateAndWaitIdle(ctx, conn, app.srv.URL+"/", 10*time.Second); err != nil {
		t.Fatal(err)
	}
	return s
}

func (s *icptSession) waitFor(cond func() bool, what string) {
	s.t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			s.t.Fatalf("timed out waiting for: %s", what)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func (s *icptSession) addRule(spec InterceptSpec) string {
	s.t.Helper()
	rule, err := NewInterceptRule(todoCorpus(), spec)
	if err != nil {
		s.t.Fatal(err)
	}
	id, err := s.c.AddIntercept(s.ctx, rule)
	if err != nil {
		s.t.Fatal(err)
	}
	return id
}

// call makes the page issue the request and returns what the page saw.
func (s *icptSession) call(method, path string) icptResult {
	s.t.Helper()
	raw, err := EvalJSON(s.ctx, s.conn, fmt.Sprintf(`call(%q, %q)`, method, path))
	if err != nil {
		s.t.Fatal(err)
	}
	var r icptResult
	if err := json.Unmarshal(raw, &r); err != nil {
		s.t.Fatalf("%s: %v", raw, err)
	}
	return r
}

// TestInterceptFailsANamedRequest_Chrome: a rule on AddTodo makes the page's
// POST see a 500 it never got from the server, and leaves every other request
// (the same route under another method, another route) to the real server.
func TestInterceptFailsANamedRequest_Chrome(t *testing.T) {
	s := newIcptSession(t)
	s.addRule(InterceptSpec{Request: "AddTodo", Status: 500})

	before := s.app.hits.Load()
	r := s.call("POST", "/api/todos")
	if r.Status != 500 || r.Error != "" {
		t.Fatalf("POST /api/todos: page saw %+v, want status 500", r)
	}
	if r.Body != `{"error":"Internal Server Error"}` {
		t.Errorf("body = %q, want the default JSON error", r.Body)
	}
	if s.app.hits.Load() != before {
		t.Error("the stubbed request reached the server")
	}

	// The same route under GET is ListTodos, not AddTodo: untouched.
	if r := s.call("GET", "/api/todos"); r.Status != 200 || r.Body != `[{"id":1,"title":"real"}]` {
		t.Errorf("GET /api/todos: page saw %+v, want the server's list", r)
	}
	if s.app.hits.Load() != before+1 {
		t.Errorf("the unmatched GET should reach the server once, hits +%d", s.app.hits.Load()-before)
	}
}

func TestInterceptStubBody_Chrome(t *testing.T) {
	s := newIcptSession(t)
	s.addRule(InterceptSpec{Request: "ListTodos", Status: 200, Body: strp(`[{"id":9,"title":"stub"}]`)})
	if r := s.call("GET", "/api/todos"); r.Status != 200 || r.Body != `[{"id":9,"title":"stub"}]` {
		t.Errorf("page saw %+v, want the stub", r)
	}
}

func TestInterceptAbortIsANetworkError_Chrome(t *testing.T) {
	s := newIcptSession(t)
	s.addRule(InterceptSpec{Request: "AddTodo", Abort: true})
	r := s.call("POST", "/api/todos")
	if r.Error == "" || r.Status != 0 {
		t.Fatalf("page saw %+v, want a network error (fetch rejects)", r)
	}
	if s.app.hits.Load() != 0 {
		t.Error("an aborted request reached the server")
	}
}

// TestInterceptDelayDelaysWithoutFailing_Chrome: a delay holds the request, then
// lets the real one through: the page sees the server's own answer, late.
func TestInterceptDelayDelaysWithoutFailing_Chrome(t *testing.T) {
	s := newIcptSession(t)
	s.addRule(InterceptSpec{Request: "ListTodos", DelayMs: 700})

	r := s.call("GET", "/api/todos")
	if r.Status != 200 || r.Body != `[{"id":1,"title":"real"}]` {
		t.Fatalf("page saw %+v, want the real answer", r)
	}
	if r.Ms < 650 {
		t.Errorf("answered in %dms, want at least the 700ms delay", r.Ms)
	}
	if s.app.hits.Load() != 1 {
		t.Errorf("server hits = %d, want the request to arrive once", s.app.hits.Load())
	}
	// A different request is not slowed.
	if r := s.call("POST", "/api/todos"); r.Status != 201 || r.Ms > 500 {
		t.Errorf("POST (no rule) saw %+v, want a prompt 201", r)
	}
}

// TestInterceptTimes_Chrome: --times 1 affects the first request only.
func TestInterceptTimes_Chrome(t *testing.T) {
	s := newIcptSession(t)
	s.addRule(InterceptSpec{Request: "AddTodo", Status: 503, Times: 1})

	first := s.call("POST", "/api/todos")
	second := s.call("POST", "/api/todos")
	third := s.call("POST", "/api/todos")
	if first.Status != 503 {
		t.Errorf("first POST: page saw %+v, want 503", first)
	}
	if second.Status != 201 || third.Status != 201 {
		t.Errorf("later POSTs: page saw %+v and %+v, want the server's 201", second, third)
	}
	if s.app.hits.Load() != 2 {
		t.Errorf("server hits = %d, want 2 (the first never arrived)", s.app.hits.Load())
	}
	if rules := s.c.Intercepts(); len(rules) != 0 {
		t.Errorf("a spent rule is still listed: %+v", rules)
	}
	// With the rule spent Fetch switches off: the page keeps working.
	s.waitFor(func() bool { return s.call("GET", "/api/todos").Status == 200 }, "page works after the rule is spent")
}

// TestInterceptSkipThenTimes_Chrome: --skip 1 --times 1 fails the second
// request only, the one a "do it, then undo it" action repeats.
func TestInterceptSkipThenTimes_Chrome(t *testing.T) {
	s := newIcptSession(t)
	s.addRule(InterceptSpec{Request: "AddTodo", Status: 503, Skip: 1, Times: 1})

	first := s.call("POST", "/api/todos")
	second := s.call("POST", "/api/todos")
	third := s.call("POST", "/api/todos")
	if first.Status != 201 || second.Status != 503 || third.Status != 201 {
		t.Errorf("page saw %+v, %+v, %+v; want 201, 503, 201", first, second, third)
	}
	if s.app.hits.Load() != 2 {
		t.Errorf("server hits = %d, want 2 (only the second never arrived)", s.app.hits.Load())
	}
}

// TestInterceptNetworkLog_Chrome: an intercepted request appears in the log with
// the status the page saw, marked intercepted; an untouched one is not marked.
func TestInterceptNetworkLog_Chrome(t *testing.T) {
	s := newIcptSession(t)
	s.addRule(InterceptSpec{Request: "AddTodo", Status: 500})
	s.addRule(InterceptSpec{Request: "ToggleTodo", Abort: true})

	s.call("POST", "/api/todos")
	s.call("GET", "/api/todos")
	s.call("PATCH", "/api/todos/7")

	var post, get, patch *struct {
		status      int
		text        string
		intercepted bool
	}
	s.waitFor(func() bool {
		recs, _ := s.c.Network(NetworkFilter{ResourceType: "fetch"})
		post, get, patch = nil, nil, nil
		for _, r := range recs {
			e := &struct {
				status      int
				text        string
				intercepted bool
			}{r.Status, r.StatusText, r.Intercepted}
			switch {
			case r.Method == "POST":
				post = e
			case r.Method == "GET":
				get = e
			case r.Method == "PATCH":
				patch = e
			}
		}
		return post != nil && post.status == 500 && get != nil && get.status == 200 && patch != nil && patch.text != ""
	}, "the log to show the POST at 500, the GET at 200 and the aborted PATCH")

	if !post.intercepted || post.text != "Internal Server Error" {
		t.Errorf("POST record = %+v, want intercepted with status text Internal Server Error", *post)
	}
	if get.intercepted {
		t.Errorf("GET record = %+v: a request no rule took must not be marked", *get)
	}
	if !patch.intercepted || patch.status != 0 {
		t.Errorf("aborted PATCH record = %+v, want intercepted and no status", *patch)
	}

	// And the body of the stubbed response is the stub, fetched like any other.
	recs, _ := s.c.Network(NetworkFilter{ResourceType: "fetch"})
	for _, r := range recs {
		if r.Method == "POST" {
			body, found, err := s.c.ResponseBody(s.ctx, r.Index)
			if err != nil || !found || string(body) != `{"error":"Internal Server Error"}` {
				t.Errorf("response body = %q found=%v err=%v", body, found, err)
			}
		}
	}
}

// TestInterceptSurvivesNavigationAndNewTabs_Chrome: a rule outlives the
// document it was added on, and applies in a tab opened after it.
func TestInterceptSurvivesNavigationAndNewTabs_Chrome(t *testing.T) {
	s := newIcptSession(t)
	s.addRule(InterceptSpec{Request: "AddTodo", Status: 500})

	if err := NavigateAndWaitIdle(s.ctx, s.conn, s.app.srv.URL+"/other", 10*time.Second); err != nil {
		t.Fatal(err)
	}
	if r := s.call("POST", "/api/todos"); r.Status != 500 {
		t.Errorf("after a same-origin navigation the page saw %+v, want 500", r)
	}

	// A full document load to another origin and back (a different renderer
	// process in a site-isolated Chrome) keeps the rule too.
	other := newIcptApp(t)
	if err := NavigateAndWaitIdle(s.ctx, s.conn, other.srv.URL+"/", 10*time.Second); err != nil {
		t.Fatal(err)
	}
	if r := s.call("POST", "/api/todos"); r.Status != 500 {
		t.Errorf("after a cross-origin navigation the page saw %+v, want 500", r)
	}

	// A new tab, opened with the rule in place.
	addr := s.c.addr
	tabID, conn, err := CreateTab(s.ctx, addr, "")
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	s.waitFor(func() bool { _, ok := s.c.tabConns()[tabID]; return ok }, "collector attached to the new tab")
	s.waitFor(func() bool {
		s.c.icpt.fetchMu.Lock()
		defer s.c.icpt.fetchMu.Unlock()
		return s.c.icpt.fetchOn[s.c.tabConns()[tabID]]
	}, "Fetch on in the new tab")
	if err := NavigateAndWaitIdle(s.ctx, conn, s.app.srv.URL+"/", 10*time.Second); err != nil {
		t.Fatal(err)
	}
	raw, err := EvalJSON(s.ctx, conn, `call("POST", "/api/todos")`)
	if err != nil {
		t.Fatal(err)
	}
	var r icptResult
	json.Unmarshal(raw, &r)
	if r.Status != 500 {
		t.Errorf("in a new tab the page saw %+v, want 500", r)
	}
}

// TestInterceptClearRestoresTraffic_Chrome: after a clear the page reaches the
// server again, and a request the rule was holding is let go at once.
func TestInterceptClearRestoresTraffic_Chrome(t *testing.T) {
	s := newIcptSession(t)
	id := s.addRule(InterceptSpec{Request: "AddTodo", Status: 500})
	if r := s.call("POST", "/api/todos"); r.Status != 500 {
		t.Fatalf("with the rule: %+v", r)
	}
	if n, err := s.c.ClearIntercepts(s.ctx, id); err != nil || n != 1 {
		t.Fatalf("ClearIntercepts = %d, %v", n, err)
	}
	if r := s.call("POST", "/api/todos"); r.Status != 201 {
		t.Errorf("after the clear: %+v, want the server's 201", r)
	}

	// A request held by a long delay is released by clearing its rule.
	long := s.addRule(InterceptSpec{Request: "ListTodos", DelayMs: 60_000})
	done := make(chan icptResult, 1)
	go func() { done <- s.call("GET", "/api/todos") }()
	s.waitFor(func() bool { return s.c.icpt.held.Load() == 1 }, "the request to be held")
	start := time.Now()
	if _, err := s.c.ClearIntercepts(s.ctx, long); err != nil {
		t.Fatal(err)
	}
	select {
	case r := <-done:
		if r.Status != 200 || time.Since(start) > 5*time.Second {
			t.Errorf("released request: %+v after %v", r, time.Since(start))
		}
	case <-time.After(20 * time.Second):
		t.Fatal("clearing the rule did not release the held request: the page would hang")
	}
}
