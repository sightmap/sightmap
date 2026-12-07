package main

import (
	"net/url"
	"strings"
	"testing"
	"time"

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
		{"json null is absent", js, chk("gone"), false},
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
