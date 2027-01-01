package main

import (
	"net/url"
	"testing"
)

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

func TestSinceQuery(t *testing.T) {
	if q, err := sinceQuery(""); err != nil || q.Get("since") != "navigate" {
		t.Errorf("default = %v, %v; want since=navigate", q, err)
	}
	for _, gone := range []string{"step", "run"} {
		if _, err := sinceQuery(gone); err == nil {
			t.Errorf("--since %s was accepted", gone)
		}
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
