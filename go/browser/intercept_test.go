package browser

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"github.com/sightmap/sightmap/go/sightmap"
)

func todoCorpus() *sightmap.Corpus {
	return &sightmap.Corpus{
		Requests: []sightmap.RequestDef{
			{Name: "ListTodos", Route: "/api/todos", Method: "GET"},
			{Name: "AddTodo", Route: "/api/todos", Method: "POST"},
			{Name: "ToggleTodo", Route: "/api/todos/:id", Method: "PATCH"},
		},
	}
}

func strp(s string) *string { return &s }

func TestNewInterceptRuleResolvesCorpusName(t *testing.T) {
	r, err := NewInterceptRule(todoCorpus(), InterceptSpec{Request: "AddTodo", Status: 500})
	if err != nil {
		t.Fatal(err)
	}
	// The rule takes the named request's method AND route: a GET to the same
	// route is a different request (ListTodos) and is left alone.
	if !r.matches("http://app.test/api/todos", "POST") {
		t.Error("AddTodo rule should match POST /api/todos")
	}
	if r.matches("http://app.test/api/todos", "GET") {
		t.Error("AddTodo rule must not match GET /api/todos (that is ListTodos)")
	}
	if r.matches("http://app.test/api/todos/3", "POST") {
		t.Error("AddTodo rule must not match /api/todos/3")
	}
	if got := strings.Join(r.Routes, ","); got != "POST /api/todos" {
		t.Errorf("Routes = %q", got)
	}

	// A :param segment in the corpus route is one segment.
	r, err = NewInterceptRule(todoCorpus(), InterceptSpec{Request: "ToggleTodo", Abort: true})
	if err != nil {
		t.Fatal(err)
	}
	if !r.matches("http://app.test/api/todos/42?x=1", "PATCH") || r.matches("http://app.test/api/todos/42/x", "PATCH") {
		t.Error("ToggleTodo should match one id segment, with a query string ignored")
	}
}

func TestNewInterceptRuleURLForm(t *testing.T) {
	r, err := NewInterceptRule(nil, InterceptSpec{URL: "/api/**", Method: "post", Status: 503})
	if err != nil {
		t.Fatal(err)
	}
	if !r.matches("http://app.test/api/a/b", "POST") || r.matches("http://app.test/api/a/b", "GET") {
		t.Error("--url with --method should match that method only")
	}
	r, err = NewInterceptRule(nil, InterceptSpec{URL: "/api/**", Status: 503})
	if err != nil {
		t.Fatal(err)
	}
	if !r.matches("http://app.test/api/a", "GET") || !r.matches("http://app.test/api/a", "DELETE") {
		t.Error("--url without --method should match any method")
	}
}

func TestNewInterceptRuleErrors(t *testing.T) {
	cases := []struct {
		name string
		corp *sightmap.Corpus
		spec InterceptSpec
		want string
	}{
		{"unknown name lists the known ones", todoCorpus(), InterceptSpec{Request: "Nope", Status: 500}, "known: AddTodo, ListTodos, ToggleTodo"},
		{"no corpus", nil, InterceptSpec{Request: "AddTodo", Status: 500}, "--url GLOB"},
		{"neither target", todoCorpus(), InterceptSpec{Status: 500}, "name a corpus request"},
		{"both targets", todoCorpus(), InterceptSpec{Request: "AddTodo", URL: "/x", Status: 500}, "not both"},
		{"method with a name", todoCorpus(), InterceptSpec{Request: "AddTodo", Method: "GET", Status: 500}, "--method only goes with --url"},
		{"full url", nil, InterceptSpec{URL: "http://app.test/api", Status: 500}, "route glob"},
		{"bad route query", nil, InterceptSpec{URL: "/api?=x", Status: 500}, "route"},
		{"no effect", todoCorpus(), InterceptSpec{Request: "AddTodo"}, "nothing to do"},
		{"abort with status", todoCorpus(), InterceptSpec{Request: "AddTodo", Abort: true, Status: 500}, "--abort"},
		{"abort with body", todoCorpus(), InterceptSpec{Request: "AddTodo", Abort: true, Body: strp("{}")}, "--abort"},
		{"status out of range", todoCorpus(), InterceptSpec{Request: "AddTodo", Status: 700}, "200 to 599"},
		{"negative times", todoCorpus(), InterceptSpec{Request: "AddTodo", Status: 500, Times: -1}, "--times"},
		{"negative skip", todoCorpus(), InterceptSpec{Request: "AddTodo", Status: 500, Skip: -1}, "--skip must be 0 or more, got -1"},
		{"negative delay", todoCorpus(), InterceptSpec{Request: "AddTodo", DelayMs: -5}, "--delay"},
		{"body not json", todoCorpus(), InterceptSpec{Request: "AddTodo", Body: strp("nope")}, "not valid JSON"},
		{"content type without body", todoCorpus(), InterceptSpec{Request: "AddTodo", Status: 500, ContentType: "text/plain"}, "--content-type"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewInterceptRule(tc.corp, tc.spec)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("err = %v, want it to contain %q", err, tc.want)
			}
		})
	}
}

func TestInterceptRuleAnswer(t *testing.T) {
	mk := func(spec InterceptSpec) *InterceptRule {
		t.Helper()
		r, err := NewInterceptRule(todoCorpus(), spec)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	// A bare error status gets a small JSON error body, not an empty one.
	r := mk(InterceptSpec{Request: "AddTodo", Status: 500})
	if r.Body != `{"error":"Internal Server Error"}` || r.ContentType != "application/json" {
		t.Errorf("500 default: body=%q type=%q", r.Body, r.ContentType)
	}
	// No-content statuses carry no body.
	if r := mk(InterceptSpec{Request: "AddTodo", Status: 204}); r.Body != "" {
		t.Errorf("204 body = %q, want none", r.Body)
	}
	// A body alone is a 200.
	if r := mk(InterceptSpec{Request: "ListTodos", Body: strp(`[]`)}); r.Status != 200 || r.Body != "[]" {
		t.Errorf("body alone: status=%d body=%q", r.Status, r.Body)
	}
	// An explicit body is kept as given, even an empty one.
	if r := mk(InterceptSpec{Request: "AddTodo", Status: 500, Body: strp("")}); r.Body != "" {
		t.Errorf("explicit empty body replaced by %q", r.Body)
	}
	// A delay alone is a pass-through, not an answer.
	if r := mk(InterceptSpec{Request: "ListTodos", DelayMs: 100}); r.Status != 0 || r.Abort {
		t.Errorf("delay alone should pass through, got status=%d abort=%v", r.Status, r.Abort)
	}
	// A non-JSON body is fine with its own content type.
	if r := mk(InterceptSpec{Request: "AddTodo", Body: strp("oops"), ContentType: "text/plain"}); r.ContentType != "text/plain" {
		t.Errorf("content type = %q", r.ContentType)
	}
}

func TestInterceptTimes(t *testing.T) {
	var tab interceptTable
	r, _ := NewInterceptRule(todoCorpus(), InterceptSpec{Request: "AddTodo", Status: 500, Times: 2})
	tab.add(r)
	const u = "http://app.test/api/todos"

	if _, ok := tab.take(u, "GET"); ok {
		t.Fatal("GET must not take a POST rule's match")
	}
	if len(tab.list()) != 1 || tab.list()[0].Hits != 0 || tab.list()[0].Left != 2 {
		t.Fatalf("a non-match must not count: %+v", tab.list())
	}
	got, ok := tab.take(u, "POST")
	if !ok || got.Left != 1 {
		t.Fatalf("first POST: ok=%v left=%d, want a match with 1 left", ok, got.Left)
	}
	if _, ok := tab.take(u, "POST"); !ok {
		t.Fatal("second POST should still match")
	}
	if _, ok := tab.take(u, "POST"); ok {
		t.Fatal("third POST must pass: the rule was for the next 2")
	}
	if !tab.empty() {
		t.Error("a spent rule should leave the table")
	}
}

// --skip N lets the first N matches through untouched, then the rule acts.
func TestInterceptSkip(t *testing.T) {
	var tab interceptTable
	r, err := NewInterceptRule(todoCorpus(), InterceptSpec{Request: "AddTodo", Status: 500, Skip: 2})
	if err != nil {
		t.Fatal(err)
	}
	tab.add(r)
	const u = "http://app.test/api/todos"

	if _, ok := tab.take(u, "GET"); ok {
		t.Fatal("a non-match must not use up a skip")
	}
	for i := 1; i <= 2; i++ {
		if _, ok := tab.take(u, "POST"); ok {
			t.Fatalf("POST %d must pass: the rule skips the first 2", i)
		}
		l := tab.list()[0]
		if l.Hits != 0 || l.SkipLeft != 2-i || l.Skip != 2 || r.inflight != 0 {
			t.Fatalf("after skip %d: hits=%d skipLeft=%d skip=%d inflight=%d; a skipped match is neither a hit nor in flight", i, l.Hits, l.SkipLeft, l.Skip, r.inflight)
		}
	}
	for i := 3; i <= 5; i++ {
		if got, ok := tab.take(u, "POST"); !ok || got.ID != r.ID {
			t.Fatalf("POST %d: ok=%v, want the rule to act (no --times: every one after the skip)", i, ok)
		}
	}
	if l := tab.list()[0]; l.Hits != 3 {
		t.Errorf("hits = %d, want 3 (the skipped two do not count)", l.Hits)
	}
}

// --skip 1 --times 1: the second request only. Times counts from the first
// match after the skips, and the rule is spent after it.
func TestInterceptSkipThenTimes(t *testing.T) {
	var tab interceptTable
	r, _ := NewInterceptRule(todoCorpus(), InterceptSpec{Request: "AddTodo", Status: 500, Skip: 1, Times: 1})
	tab.add(r)
	const u = "http://app.test/api/todos"
	if l := tab.list()[0]; l.Left != 1 || l.SkipLeft != 1 {
		t.Fatalf("new rule: left=%d skipLeft=%d, want 1 and 1", l.Left, l.SkipLeft)
	}
	if _, ok := tab.take(u, "POST"); ok {
		t.Fatal("first POST must pass")
	}
	if l := tab.list()[0]; l.Left != 1 {
		t.Errorf("left = %d after the skip, want 1: Times counts only once the skips are done", l.Left)
	}
	got, ok := tab.take(u, "POST")
	if !ok || got.Left != 0 || got.Hits != 1 {
		t.Fatalf("second POST: ok=%v left=%d hits=%d, want the rule to act once", ok, got.Left, got.Hits)
	}
	if _, ok := tab.take(u, "POST"); ok {
		t.Fatal("third POST must pass: the rule was for the 2nd only")
	}
	if !tab.empty() {
		t.Error("a spent rule should leave the table")
	}
}

// A skipped match is handled as if the rule did not name it, so an older rule
// for the same request acts on it.
func TestInterceptSkippedMatchGoesToOlderRule(t *testing.T) {
	var tab interceptTable
	standing, _ := NewInterceptRule(nil, InterceptSpec{URL: "/api/todos", DelayMs: 50})
	fail, _ := NewInterceptRule(nil, InterceptSpec{URL: "/api/todos", Status: 500, Skip: 1, Times: 1})
	tab.add(standing)
	tab.add(fail)
	const u = "http://a.test/api/todos"

	got, ok := tab.take(u, "GET")
	if !ok || got.ID != standing.ID {
		t.Fatalf("first match: ok=%v id=%s, want the older rule %s (the newer one skips it)", ok, got.ID, standing.ID)
	}
	if standing.Hits != 1 || fail.Hits != 0 {
		t.Errorf("hits: older %d, newer %d, want 1 and 0", standing.Hits, fail.Hits)
	}
	got, ok = tab.take(u, "GET")
	if !ok || got.ID != fail.ID {
		t.Fatalf("second match: ok=%v id=%s, want the newer rule %s", ok, got.ID, fail.ID)
	}
	got, _ = tab.take(u, "GET")
	if got.ID != standing.ID {
		t.Errorf("third match = %s, want the older rule again once the newer one is spent", got.ID)
	}
}

func TestInterceptSkipIsExactUnderConcurrency(t *testing.T) {
	var tab interceptTable
	r, _ := NewInterceptRule(nil, InterceptSpec{URL: "/x", Status: 500, Skip: 3, Times: 4})
	tab.add(r)
	var wg sync.WaitGroup
	var hits atomic.Int32
	for range 50 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, ok := tab.take("http://a.test/x", "GET"); ok {
				hits.Add(1)
			}
		}()
	}
	wg.Wait()
	if hits.Load() != 4 {
		t.Errorf("%d matches taken, want exactly 4 after 3 skips", hits.Load())
	}
}

func TestInterceptTimesIsExactUnderConcurrency(t *testing.T) {
	var tab interceptTable
	r, _ := NewInterceptRule(nil, InterceptSpec{URL: "/x", Status: 500, Times: 5})
	tab.add(r)
	var wg sync.WaitGroup
	var mu sync.Mutex
	hits := 0
	for range 50 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, ok := tab.take("http://a.test/x", "GET"); ok {
				mu.Lock()
				hits++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if hits != 5 {
		t.Errorf("%d matches taken, want exactly 5", hits)
	}
}

func TestInterceptNewestRuleWins(t *testing.T) {
	var tab interceptTable
	slow, _ := NewInterceptRule(nil, InterceptSpec{URL: "/api/**", DelayMs: 50})
	fail, _ := NewInterceptRule(nil, InterceptSpec{URL: "/api/todos", Status: 500, Times: 1})
	tab.add(slow)
	tab.add(fail)
	got, _ := tab.take("http://a.test/api/todos", "GET")
	if got.ID != fail.ID {
		t.Errorf("first match = %s, want the newer rule %s", got.ID, fail.ID)
	}
	// The newer rule is spent; the standing one applies again.
	got, _ = tab.take("http://a.test/api/todos", "GET")
	if got.ID != slow.ID {
		t.Errorf("second match = %s, want the older rule %s", got.ID, slow.ID)
	}
}

func TestInterceptRemove(t *testing.T) {
	var tab interceptTable
	a, _ := NewInterceptRule(nil, InterceptSpec{URL: "/a", Status: 500})
	b, _ := NewInterceptRule(nil, InterceptSpec{URL: "/b", Status: 500})
	tab.add(a)
	tab.add(b)
	if a.ID == "" || a.ID == b.ID {
		t.Fatalf("ids %q %q", a.ID, b.ID)
	}
	if n := tab.remove("nope"); n != 0 {
		t.Errorf("removed %d for an unknown id", n)
	}
	if n := tab.remove(a.ID); n != 1 || len(tab.list()) != 1 {
		t.Errorf("remove(a) = %d, %d left", n, len(tab.list()))
	}
	select {
	case <-a.done:
	default:
		t.Error("clearing a rule should signal the requests it holds")
	}
	if n := tab.remove(""); n != 1 || !tab.empty() {
		t.Errorf("remove all = %d, empty=%v", n, tab.empty())
	}
}

func TestInterceptFulfillment(t *testing.T) {
	r, _ := NewInterceptRule(nil, InterceptSpec{URL: "/x", Status: 500})
	r.ID = "icpt-1"
	code, hs, body := r.fulfillment(map[string]string{"origin": "http://app.test"})
	if code != 500 || string(body) != `{"error":"Internal Server Error"}` {
		t.Errorf("code=%d body=%s", code, body)
	}
	got := map[string]string{}
	for _, h := range hs {
		got[h.Name] = h.Value
	}
	if got["Content-Type"] != "application/json" || got["Access-Control-Allow-Origin"] != "http://app.test" || got["X-Sightmap-Intercepted"] != "icpt-1" {
		t.Errorf("headers = %v", got)
	}
	// Same-origin requests carry no Origin, so no CORS headers are invented.
	_, hs, _ = r.fulfillment(nil)
	for _, h := range hs {
		if strings.HasPrefix(h.Name, "Access-Control") {
			t.Errorf("unexpected %s on a same-origin stub", h.Name)
		}
	}
}

// ── the paused-request handler, against a fake CDP endpoint ─────────────────

// fetchBrowser is a fake Chrome that records every command with its params and
// lets a test send events to the collector.
type fetchBrowser struct {
	t    *testing.T
	addr string

	mu     sync.Mutex
	calls  []fetchCall
	reject map[string]string // method -> CDP error message to answer with
	ws     *websocket.Conn
	wsMu   sync.Mutex
}

type fetchCall struct {
	Method string
	Params map[string]any
}

func newFetchBrowser(t *testing.T) *fetchBrowser {
	t.Helper()
	fb := &fetchBrowser{t: t}
	mux := http.NewServeMux()
	srv := httptest.NewUnstartedServer(mux)
	mux.HandleFunc("/json/list", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode([]map[string]string{{
			"id": "tab-1", "type": "page", "url": "http://fake.test/",
			"webSocketDebuggerUrl": "ws://" + r.Host + "/ws",
		}})
	})
	mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		ws, err := wsUpgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		fb.wsMu.Lock()
		fb.ws = ws
		fb.wsMu.Unlock()
		go func() {
			for {
				_, raw, err := ws.ReadMessage()
				if err != nil {
					return
				}
				var req struct {
					ID     int64          `json:"id"`
					Method string         `json:"method"`
					Params map[string]any `json:"params"`
				}
				if json.Unmarshal(raw, &req) != nil {
					continue
				}
				fb.mu.Lock()
				fb.calls = append(fb.calls, fetchCall{req.Method, req.Params})
				msg, rejected := fb.reject[req.Method]
				fb.mu.Unlock()
				resp := map[string]any{"id": req.ID, "result": map[string]any{}}
				if rejected {
					resp = map[string]any{"id": req.ID, "error": map[string]any{"code": -32602, "message": msg}}
				}
				reply, _ := json.Marshal(resp)
				fb.wsMu.Lock()
				ws.WriteMessage(websocket.TextMessage, reply)
				fb.wsMu.Unlock()
			}
		}()
	})
	srv.Start()
	t.Cleanup(srv.Close)
	fb.addr = srv.Listener.Addr().String()
	return fb
}

func (fb *fetchBrowser) callsTo(method string) []fetchCall {
	fb.mu.Lock()
	defer fb.mu.Unlock()
	var out []fetchCall
	for _, c := range fb.calls {
		if c.Method == method {
			out = append(out, c)
		}
	}
	return out
}

func (fb *fetchBrowser) pause(requestID, method, url string) {
	fb.t.Helper()
	ev, _ := json.Marshal(map[string]any{
		"method": "Fetch.requestPaused",
		"params": map[string]any{
			"requestId": requestID, "networkId": "net-" + requestID,
			"request": map[string]any{"url": url, "method": method, "headers": map[string]string{}},
		},
	})
	fb.wsMu.Lock()
	defer fb.wsMu.Unlock()
	if err := fb.ws.WriteMessage(websocket.TextMessage, ev); err != nil {
		fb.t.Fatal(err)
	}
}

func startInterceptCollector(t *testing.T) (*Collector, *fetchBrowser) {
	t.Helper()
	fb := newFetchBrowser(t)
	c := NewCollector(fb.addr)
	c.Start()
	t.Cleanup(c.Stop)
	waitForTabs(t, c, 1, "collector never attached the fake tab")
	return c, fb
}

func fetchRequestIDs(calls []fetchCall) []string {
	var ids []string
	for _, c := range calls {
		ids = append(ids, c.Params["requestId"].(string))
	}
	return ids
}

func TestInterceptReleasesEveryPausedRequest(t *testing.T) {
	c, fb := startInterceptCollector(t)
	ctx := context.Background()

	// No rule: Fetch is never switched on, so nothing can pause.
	if n := len(fb.callsTo("Fetch.enable")); n != 0 {
		t.Fatalf("Fetch.enable sent with no rule (%d)", n)
	}

	rule, _ := NewInterceptRule(todoCorpus(), InterceptSpec{Request: "AddTodo", Status: 500})
	if _, err := c.AddIntercept(ctx, rule); err != nil {
		t.Fatal(err)
	}
	enables := fb.callsTo("Fetch.enable")
	if len(enables) != 1 {
		t.Fatalf("Fetch.enable sent %d times, want 1", len(enables))
	}
	if p, _ := json.Marshal(enables[0].Params); !strings.Contains(string(p), `"urlPattern":"*"`) || !strings.Contains(string(p), `"requestStage":"Request"`) {
		t.Errorf("Fetch.enable params = %s", p)
	}

	// An unmatched request (a script, the wrong method, the wrong route) is
	// continued, untouched, at once.
	fb.pause("r1", "GET", "http://app.test/app.js")
	fb.pause("r2", "GET", "http://app.test/api/todos")
	fb.pause("r3", "POST", "http://app.test/api/other")
	waitFor(t, func() bool { return len(fb.callsTo("Fetch.continueRequest")) == 3 }, "three unmatched requests continued")
	if n := len(fb.callsTo("Fetch.fulfillRequest")) + len(fb.callsTo("Fetch.failRequest")); n != 0 {
		t.Errorf("%d unmatched requests were answered or failed", n)
	}

	// The matched one is answered with the rule's status.
	fb.pause("r4", "POST", "http://app.test/api/todos")
	waitFor(t, func() bool { return len(fb.callsTo("Fetch.fulfillRequest")) == 1 }, "the matched request fulfilled")
	f := fb.callsTo("Fetch.fulfillRequest")[0]
	if f.Params["requestId"] != "r4" || f.Params["responseCode"] != float64(500) {
		t.Errorf("fulfill params = %v", f.Params)
	}
	if got := fetchRequestIDs(fb.callsTo("Fetch.continueRequest")); strings.Join(got, ",") == "" {
		t.Error("no continues recorded")
	}
}

func TestInterceptTimesLeavesLaterRequestsAlone(t *testing.T) {
	c, fb := startInterceptCollector(t)
	rule, _ := NewInterceptRule(todoCorpus(), InterceptSpec{Request: "AddTodo", Abort: true, Times: 1})
	if _, err := c.AddIntercept(context.Background(), rule); err != nil {
		t.Fatal(err)
	}
	fb.pause("a", "POST", "http://app.test/api/todos")
	fb.pause("b", "POST", "http://app.test/api/todos")
	waitFor(t, func() bool {
		return len(fb.callsTo("Fetch.failRequest")) == 1 && len(fb.callsTo("Fetch.continueRequest")) == 1
	}, "first request failed, second continued")
	if got := fetchRequestIDs(fb.callsTo("Fetch.failRequest")); got[0] != "a" {
		t.Errorf("failed %v, want the first request", got)
	}
	// With the rule spent and nothing held, interception switches itself off.
	waitFor(t, func() bool { return len(fb.callsTo("Fetch.disable")) == 1 }, "Fetch.disable once the rule is spent")
}

func TestInterceptDelayPassesThroughAndClearReleases(t *testing.T) {
	c, fb := startInterceptCollector(t)
	ctx := context.Background()
	rule, _ := NewInterceptRule(todoCorpus(), InterceptSpec{Request: "ListTodos", DelayMs: 150})
	if _, err := c.AddIntercept(ctx, rule); err != nil {
		t.Fatal(err)
	}

	start := time.Now()
	fb.pause("slow", "GET", "http://app.test/api/todos")
	waitFor(t, func() bool { return len(fb.callsTo("Fetch.continueRequest")) == 1 }, "the delayed request continued")
	if d := time.Since(start); d < 140*time.Millisecond {
		t.Errorf("released after %v, want at least the 150ms delay", d)
	}
	if n := len(fb.callsTo("Fetch.fulfillRequest")) + len(fb.callsTo("Fetch.failRequest")); n != 0 {
		t.Error("a delay alone must not answer or fail the request")
	}

	// Clearing the rule releases a request it is holding, and does not wait out
	// the delay.
	long, _ := NewInterceptRule(todoCorpus(), InterceptSpec{Request: "AddTodo", DelayMs: 60_000})
	if _, err := c.AddIntercept(ctx, long); err != nil {
		t.Fatal(err)
	}
	fb.pause("held", "POST", "http://app.test/api/todos")
	waitFor(t, func() bool { return c.icpt.held.Load() == 1 }, "the request is held")
	if n, err := c.ClearIntercepts(ctx, long.ID); err != nil || n != 1 {
		t.Fatalf("ClearIntercepts = %d, %v", n, err)
	}
	waitFor(t, func() bool { return len(fb.callsTo("Fetch.continueRequest")) == 2 }, "the held request released by the clear")
	// The delayed rule from before is still there, so Fetch stays on.
	if n := len(fb.callsTo("Fetch.disable")); n != 0 {
		t.Errorf("Fetch.disable sent (%d) while a rule remains", n)
	}
	if _, err := c.ClearIntercepts(ctx, ""); err != nil {
		t.Fatal(err)
	}
	if n := len(fb.callsTo("Fetch.disable")); n != 1 {
		t.Errorf("Fetch.disable sent %d times after clearing every rule, want 1", n)
	}
}

func TestInterceptLeavesCORSPreflightAndOwnTrafficAlone(t *testing.T) {
	c, fb := startInterceptCollector(t)
	c.IgnoreServerPort(7891)
	rule, _ := NewInterceptRule(nil, InterceptSpec{URL: "/**", Status: 500})
	if _, err := c.AddIntercept(context.Background(), rule); err != nil {
		t.Fatal(err)
	}
	ev, _ := json.Marshal(map[string]any{"method": "Fetch.requestPaused", "params": map[string]any{
		"requestId": "pre", "networkId": "net-pre",
		"request": map[string]any{"url": "http://api.test/x", "method": "OPTIONS",
			"headers": map[string]string{"Access-Control-Request-Method": "POST"}},
	}})
	fb.wsMu.Lock()
	fb.ws.WriteMessage(websocket.TextMessage, ev)
	fb.wsMu.Unlock()
	fb.pause("own", "GET", "http://127.0.0.1:7891/sightmap/version")
	waitFor(t, func() bool { return len(fb.callsTo("Fetch.continueRequest")) == 2 }, "preflight and own traffic continued")
	if n := len(fb.callsTo("Fetch.fulfillRequest")); n != 0 {
		t.Errorf("%d answered", n)
	}
	if got := c.Intercepts()[0].Hits; got != 0 {
		t.Errorf("hits = %d: neither should count", got)
	}
}

func TestInterceptMarksTheNetworkRecord(t *testing.T) {
	c, fb := startInterceptCollector(t)
	rule, _ := NewInterceptRule(todoCorpus(), InterceptSpec{Request: "AddTodo", Abort: true})
	if _, err := c.AddIntercept(context.Background(), rule); err != nil {
		t.Fatal(err)
	}
	// The Fetch event can beat the Network event that creates the record, so the
	// mark has to survive arriving first.
	fb.pause("m1", "POST", "http://app.test/api/todos")
	waitFor(t, func() bool { return len(fb.callsTo("Fetch.failRequest")) == 1 }, "request failed")
	c.addNetwork(networkRecord{Request: sightmap.Request{Method: "POST", URL: "http://app.test/api/todos"}, requestID: "net-m1"})
	// And arriving second: a request the rule did not take is not marked.
	c.addNetwork(networkRecord{Request: sightmap.Request{Method: "GET", URL: "http://app.test/api/todos"}, requestID: "net-m2"})

	got, _ := c.Network(NetworkFilter{})
	if len(got) != 2 {
		t.Fatalf("%d records", len(got))
	}
	if !got[0].Intercepted || got[0].StatusText != "aborted by intercept" {
		t.Errorf("aborted record = %+v", got[0])
	}
	if got[1].Intercepted {
		t.Error("an untouched request must not be marked")
	}
}

func (fb *fetchBrowser) rejectMethod(method, msg string) {
	fb.mu.Lock()
	defer fb.mu.Unlock()
	if fb.reject == nil {
		fb.reject = map[string]string{}
	}
	fb.reject[method] = msg
}

// A status with no standard reason phrase (499) must still send a nonempty one,
// which Chromium requires.
func TestInterceptStubWithUnnamedStatusSendsAPhrase(t *testing.T) {
	c, fb := startInterceptCollector(t)
	rule, err := NewInterceptRule(todoCorpus(), InterceptSpec{Request: "AddTodo", Status: 499})
	if err != nil {
		t.Fatal(err)
	}
	if rule.Body == "" || strings.Contains(rule.Body, `""`) {
		t.Errorf("default body for 499 = %q, want a nonempty error message", rule.Body)
	}
	if _, err := c.AddIntercept(context.Background(), rule); err != nil {
		t.Fatal(err)
	}
	fb.pause("odd", "POST", "http://app.test/api/todos")
	waitFor(t, func() bool { return len(fb.callsTo("Fetch.fulfillRequest")) == 1 }, "the stub answered")
	if p, _ := fb.callsTo("Fetch.fulfillRequest")[0].Params["responsePhrase"].(string); p == "" {
		t.Error("responsePhrase is empty: Chromium rejects that and the request stays paused")
	}
}

// If the browser refuses the stub anyway, the request goes through instead of
// staying paused for as long as the rule exists.
func TestInterceptRefusedAnswerLetsTheRequestThrough(t *testing.T) {
	c, fb := startInterceptCollector(t)
	fb.rejectMethod("Fetch.fulfillRequest", "Invalid parameters")
	rule, _ := NewInterceptRule(todoCorpus(), InterceptSpec{Request: "AddTodo", Status: 500})
	if _, err := c.AddIntercept(context.Background(), rule); err != nil {
		t.Fatal(err)
	}
	fb.pause("refused", "POST", "http://app.test/api/todos")
	waitFor(t, func() bool { return len(fb.callsTo("Fetch.continueRequest")) == 1 }, "the refused stub fell back to continueRequest")
	waitFor(t, func() bool { return c.icpt.held.Load() == 0 }, "the request is no longer held")
}

func TestInterceptRuleRejectsHeaderInjectionInContentType(t *testing.T) {
	_, err := NewInterceptRule(nil, InterceptSpec{URL: "/x", Body: strp("x"), ContentType: "text/plain\r\nX-Evil: 1"})
	if err == nil {
		t.Fatal("a content type with a line break was accepted")
	}
}

// A rule with --times that runs out while its last request is still waiting out
// a delay is no longer in the table, but clearing must still cancel that wait.
func TestInterceptClearCancelsTheDelayOfASpentRule(t *testing.T) {
	c, fb := startInterceptCollector(t)
	ctx := context.Background()
	rule, _ := NewInterceptRule(todoCorpus(), InterceptSpec{Request: "AddTodo", Status: 500, DelayMs: 60_000, Times: 1})
	if _, err := c.AddIntercept(ctx, rule); err != nil {
		t.Fatal(err)
	}
	fb.pause("last", "POST", "http://app.test/api/todos")
	waitFor(t, func() bool { return c.icpt.held.Load() == 1 }, "the request is held")
	if len(c.Intercepts()) != 0 {
		t.Fatal("a spent rule must not be listed or match again")
	}
	if n, err := c.ClearIntercepts(ctx, rule.ID); err != nil || n != 1 {
		t.Fatalf("ClearIntercepts(%s) = %d, %v; want the spent rule found", rule.ID, n, err)
	}
	waitFor(t, func() bool { return len(fb.callsTo("Fetch.continueRequest")) == 1 }, "the clear released the delayed request")
	if n := len(fb.callsTo("Fetch.fulfillRequest")); n != 0 {
		t.Errorf("the stub was applied after the user cleared the rule (%d fulfills)", n)
	}
	// And a spent rule never matches again.
	fb.pause("after", "POST", "http://app.test/api/todos")
	waitFor(t, func() bool { return len(fb.callsTo("Fetch.continueRequest")) == 2 }, "a later request passes")
}

func TestInterceptClearAllReachesSpentRules(t *testing.T) {
	var tab interceptTable
	r, _ := NewInterceptRule(nil, InterceptSpec{URL: "/x", Status: 500, DelayMs: 1000, Times: 1})
	tab.add(r)
	if _, ok := tab.take("http://a.test/x", "GET"); !ok {
		t.Fatal("first match")
	}
	if n := tab.remove(""); n != 1 {
		t.Fatalf("remove all = %d, want the spent rule", n)
	}
	select {
	case <-r.done:
	default:
		t.Error("clear-all did not signal the spent rule's request")
	}
	// A spent rule with nothing in flight is forgotten once its request settles.
	r2, _ := NewInterceptRule(nil, InterceptSpec{URL: "/y", Status: 500, Times: 1})
	tab.add(r2)
	tab.take("http://a.test/y", "GET")
	tab.settle(r2.ID)
	if n := tab.remove(""); n != 0 {
		t.Errorf("a settled spent rule was still held (%d)", n)
	}
}

// A tab whose collector connection closed is reattached under the same target id
// (see detachTabs). The new connection starts with Fetch off, so a standing rule
// must switch it on again there, or the reattached tab's requests are never
// intercepted.
func TestInterceptReenablesFetchOnAReattachedTab(t *testing.T) {
	c, fb := startInterceptCollector(t)
	rule, _ := NewInterceptRule(todoCorpus(), InterceptSpec{Request: "AddTodo", Status: 500})
	if _, err := c.AddIntercept(context.Background(), rule); err != nil {
		t.Fatal(err)
	}
	if n := len(fb.callsTo("Fetch.enable")); n != 1 {
		t.Fatalf("Fetch.enable sent %d times, want 1", n)
	}

	// The websocket ends while the target stays listed.
	fb.wsMu.Lock()
	fb.ws.Close()
	fb.wsMu.Unlock()
	waitFor(t, func() bool {
		c.tabsMu.Lock()
		defer c.tabsMu.Unlock()
		tc := c.tabs["tab-1"]
		return tc != nil && tc.conn.isClosed()
	}, "the collector's connection to notice the websocket ended")

	c.syncTabs()
	waitFor(t, func() bool { return len(fb.callsTo("Fetch.enable")) == 2 }, "Fetch.enable sent again on the reattached connection")
}
