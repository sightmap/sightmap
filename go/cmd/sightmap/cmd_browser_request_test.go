package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/sightmap/sightmap/go/browser"
	"github.com/sightmap/sightmap/go/sightmap"
)

func TestParseRequestSpec(t *testing.T) {
	cases := []struct{ in, method, pattern string }{
		{"PATCH /api/issues/*", "PATCH", "/api/issues/*"},
		{"patch /api/x", "PATCH", "/api/x"},
		{"/api/x", "", "/api/x"},
		{"DELETE", "DELETE", ""},
		{"* /api/x", "", "/api/x"},
		{"POST /api/search?q=*", "POST", "/api/search?q=*"},
	}
	for _, c := range cases {
		m, p, err := parseRequestSpec(c.in)
		if err != nil || m != c.method || p != c.pattern {
			t.Errorf("parseRequestSpec(%q) = %q %q %v; want %q %q", c.in, m, p, err, c.method, c.pattern)
		}
	}
	if _, _, err := parseRequestSpec("A B C"); err == nil {
		t.Error("three words accepted")
	}
}

func TestRequestURLMatches(t *testing.T) {
	cases := []struct {
		url, pat string
		ok       bool
	}{
		{"http://h:5173/api/issues/WEB-1", "/api/issues/*", true},
		{"http://h:5173/api/issues/WEB-1?x=1", "/api/issues/*", true}, // query ignored for a path
		{"http://h:5173/api/issues", "/api/issues/*", false},
		{"http://h:5173/api/issues", "/api/issues", true},
		{"http://h:5173/api/search?q=cat&p=2", "/api/search?q=*", true},
		{"http://h:5173/api/search?q=cat", "/api/search?q=dog", false},
		{"http://h:5173/api/x", "http://h:5173/api/*", true},
		{"http://other/api/x", "http://h:5173/api/*", false},
		{"http://h/anything", "", true},
	}
	for _, c := range cases {
		if got := requestURLMatches(c.url, c.pat); got != c.ok {
			t.Errorf("requestURLMatches(%q, %q) = %v, want %v", c.url, c.pat, got, c.ok)
		}
	}
}

func TestBodyHolds(t *testing.T) {
	js := &sightmap.Body{Content: `{"status":"done","n":3,"ok":true,"issue":{"title":"A b","labels":["x","y"]},"gone":null}`}
	form := &sightmap.Body{Content: "status=done&title=A+b"}
	chk := func(specs ...string) []bodyCheck {
		var out []bodyCheck
		for _, s := range specs {
			c, err := parseBodyCheck(s)
			if err != nil {
				t.Fatal(err)
			}
			out = append(out, c)
		}
		return out
	}
	cases := []struct {
		name string
		b    *sightmap.Body
		c    []bodyCheck
		ok   bool
	}{
		{"no checks, no body", nil, nil, true},
		{"checks, no body", nil, chk("status=done"), false},
		{"json equal", js, chk("status=done"), true},
		{"json number", js, chk("n=3"), true},
		{"json bool", js, chk("ok=true"), true},
		{"json nested", js, chk("issue.title=A b"), true},
		{"json array index", js, chk("issue.labels.1=y"), true},
		{"json differs", js, chk("status=todo"), false},
		{"json present", js, chk("issue.title"), true},
		{"json absent", js, chk("nope"), false},
		// A key whose value is JSON null is present (a body {"assignee":null} does
		// send assignee), though it has no value to compare.
		{"json null is present", js, chk("gone"), true},
		{"json null does not equal text", js, chk("gone=null"), false},
		{"json null does not equal empty", js, chk("gone="), false},
		{"json path through null is absent", js, chk("gone.x"), false},
		{"json missing key beside a null", js, chk("nope"), false},
		{"all must hold", js, chk("status=done", "n=4"), false},
		{"form", form, chk("status=done", "title=A b"), true},
		{"form differs", form, chk("status=todo"), false},
		{"form absent", form, chk("nope"), false},
	}
	for _, c := range cases {
		if got := bodyHolds(c.b, c.c); got != c.ok {
			t.Errorf("%s: bodyHolds = %v, want %v", c.name, got, c.ok)
		}
	}
	if _, err := parseBodyCheck("=x"); err == nil {
		t.Error("empty key accepted")
	}
}

func TestRequestCondition(t *testing.T) {
	patch := func(id, body string) sightmap.Request {
		r := sightmap.Request{Method: "PATCH", URL: "http://h/api/issues/" + id}
		if body != "" {
			r.ReqBody = &sightmap.Body{Content: body}
		}
		return r
	}
	st := &pageState{Requests: []sightmap.Request{
		{Method: "GET", URL: "http://h/api/issues"},
		patch("1", `{"status":"done"}`),
		patch("2", `{"status":"todo"}`),
	}}
	cases := []struct {
		name     string
		spec     string
		bodyHas  []string
		count    string
		ok       bool
		wantDesc string
	}{
		{"any patch", "PATCH /api/issues/*", nil, "", true, "a request PATCH /api/issues/* since navigate"},
		{"exactly one done", "PATCH /api/issues/*", []string{"status=done"}, "1", true, ""},
		{"exactly one patch fails", "PATCH /api/issues/*", nil, "1", false, ""},
		{"at least two", "PATCH /api/issues/*", nil, ">=2", true, ""},
		{"at most one", "PATCH /api/issues/*", nil, "<=1", false, ""},
		{"none", "DELETE /api/issues/*", nil, "0", true, "no request DELETE /api/issues/* since navigate"},
		{"none but there are", "PATCH /api/issues/*", nil, "0", false, ""},
		{"wrong method", "POST /api/issues/*", nil, "", false, ""},
	}
	for _, c := range cases {
		cond, err := requestCondition(c.spec, c.bodyHas, c.count, "")
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if got := cond.ok(st); got != c.ok {
			t.Errorf("%s: ok = %v, want %v (saw %s)", c.name, got, c.ok, cond.observed(st))
		}
		if c.wantDesc != "" && cond.desc != c.wantDesc {
			t.Errorf("%s: desc = %q, want %q", c.name, cond.desc, c.wantDesc)
		}
	}
	// A failure says what the page did send, and by which part it fell short.
	cond, _ := requestCondition("PATCH /api/issues/*", []string{"status=blocked"}, "1", "step")
	obs := cond.observed(st)
	for _, want := range []string{"0 matching", "2 by method and URL, 0 with that body", "PATCH /api/issues/1", "GET /api/issues"} {
		if !strings.Contains(obs, want) {
			t.Errorf("observed %q lacks %q", obs, want)
		}
	}
	if !strings.HasSuffix(cond.desc, "since step") {
		t.Errorf("desc %q does not name its window", cond.desc)
	}
	if _, err := requestCondition("PATCH /x", nil, "many", ""); err == nil {
		t.Error("a bad --count was accepted")
	}
	if s := listRequests(nil, 3); !strings.Contains(s, "no requests") || !strings.Contains(s, "3 earlier entries") {
		t.Errorf("empty window with drops: %q", s)
	}
}

func TestSinceQuery(t *testing.T) {
	old := stepStart
	defer func() { stepStart = old }()
	stepStart = time.Time{}
	if q, err := sinceQuery(""); err != nil || q.Get("since") != "navigate" {
		t.Errorf("default = %v, %v; want since=navigate", q, err)
	}
	if _, err := sinceQuery("step"); err == nil {
		t.Error("--since step outside a run script was accepted")
	}
	stepStart = time.UnixMilli(1234)
	if q, err := sinceQuery("step"); err != nil || q.Get("since_ts") != "1234" {
		t.Errorf("step = %v, %v", q, err)
	}
	if q, err := sinceQuery("start"); err != nil || q.Get("since_ts") == "" || q.Get("since") != "" {
		t.Errorf("start = %v, %v", q, err)
	}
	if _, err := sinceQuery("yesterday"); err == nil {
		t.Error("an unknown --since was accepted")
	}
}

func TestNetworkFilterSince(t *testing.T) {
	f, err := networkFilterFromQuery(url.Values{"method": {"PATCH"}, "since": {"navigate"}, "since_ts": {"99"}})
	if err != nil || f.Method != "PATCH" || !f.SinceNavigation || f.SinceTs != 99 {
		t.Errorf("filter = %+v, %v", f, err)
	}
	if _, err := networkFilterFromQuery(url.Values{"since": {"yesterday"}}); err == nil {
		t.Error("an unknown since was accepted")
	}
}

func TestActionStepsAreRunSteps(t *testing.T) {
	for name := range actionSteps {
		if runSteps[name] == nil {
			t.Errorf("action step %q is not a run step", name)
		}
	}
	for _, name := range []string{"get", "expect", "eval", "wait-for", "screenshot"} {
		if actionSteps[name] {
			t.Errorf("%q reads the page; it must not start a --since step window", name)
		}
	}
}

// A count condition over a window that lost entries to the ring buffer is
// conclusive only when the entries left prove it: more matches may have been
// dropped, so "none", an exact count and "at most" cannot pass, and fail as
// inconclusive; "at least" already found them.
func TestRequestConditionTruncatedWindow(t *testing.T) {
	patch := sightmap.Request{Method: "PATCH", URL: "http://h/api/issues/1"}
	cases := []struct {
		name     string
		requests []sightmap.Request
		lost     int
		count    string
		ok       bool
		saw      string // a substring of what the failure says, "" when it passes
	}{
		{"none, nothing lost", nil, 0, "0", true, ""},
		{"none, but the window lost entries", nil, 3, "0", false, "the buffer dropped 3 requests from the window"},
		{"none, one found, some lost", []sightmap.Request{patch}, 3, "0", false, ""},
		{"exactly one, nothing lost", []sightmap.Request{patch}, 0, "1", true, ""},
		{"exactly one, some lost", []sightmap.Request{patch}, 2, "1", false, "inconclusive"},
		{"at most one, some lost", []sightmap.Request{patch}, 2, "<=1", false, "inconclusive"},
		{"at most one, nothing lost", []sightmap.Request{patch}, 0, "<=1", true, ""},
		{"at least one, found, some lost", []sightmap.Request{patch}, 2, ">=1", true, ""},
		{"at least one, none found, some lost", nil, 2, ">=1", false, ""},
		{"default (at least one), found, some lost", []sightmap.Request{patch}, 5, "", true, ""},
		{"exactly two, only one left, some lost", []sightmap.Request{patch}, 2, "2", false, ""},
	}
	for _, c := range cases {
		cond, err := requestCondition("PATCH /api/issues/*", nil, c.count, "")
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		st := &pageState{Requests: c.requests, RequestsLost: c.lost, RequestsDropped: c.lost}
		if got := cond.ok(st); got != c.ok {
			t.Errorf("%s: ok = %v, want %v (saw %s)", c.name, got, c.ok, cond.observed(st))
		}
		if c.saw != "" && !strings.Contains(cond.observed(st), c.saw) {
			t.Errorf("%s: observed %q lacks %q", c.name, cond.observed(st), c.saw)
		}
		if c.ok && strings.Contains(cond.observed(st), "inconclusive") {
			t.Errorf("%s: a passing condition says inconclusive: %s", c.name, cond.observed(st))
		}
	}
}

// fetch reads successful static requests (the caller sets static=1) and reports
// both rings' drops, with how many of them fell inside the window.
func TestRequestWindowFetch(t *testing.T) {
	var gotQuery url.Values
	mux := http.NewServeMux()
	mux.HandleFunc("/devtools/network", func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.Query()
		fmt.Fprint(w, `{"entries":[{"index":4,"method":"GET","url":"http://h/logo.png","resourceType":"Image"},{"index":5,"method":"OPTIONS","url":"http://h/api","resourceType":"Preflight"}],"dropped":2,"droppedStatic":7,"droppedInWindow":3}`)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	dir := t.TempDir()
	port := 0
	fmt.Sscanf(srv.URL[strings.LastIndex(srv.URL, ":")+1:], "%d", &port)
	if err := browser.WriteSessionInfo(dir, browser.SessionInfo{Port: 9222, ServerPort: port}); err != nil {
		t.Fatal(err)
	}
	q, _ := sinceQuery("navigate")
	q.Set("static", "1")
	rd, err := requestWindow{sightmapDir: dir, query: q}.fetch()
	if err != nil {
		t.Fatal(err)
	}
	if gotQuery.Get("static") != "1" || gotQuery.Get("since") != "navigate" {
		t.Errorf("daemon query = %v, want static=1 and since=navigate", gotQuery)
	}
	if len(rd.Requests) != 1 || rd.Requests[0].URL != "http://h/logo.png" {
		t.Errorf("requests = %+v, want the image and no preflight", rd.Requests)
	}
	if rd.Dropped != 9 {
		t.Errorf("Dropped = %d, want both rings' drops (2 + 7)", rd.Dropped)
	}
	if rd.DroppedInWindow != 3 {
		t.Errorf("DroppedInWindow = %d, want 3", rd.DroppedInWindow)
	}
}
