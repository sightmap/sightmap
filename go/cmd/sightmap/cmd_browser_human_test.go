package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/sightmap/sightmap/go/browser"
)

func TestInputLogAppendsAndReadsSince(t *testing.T) {
	mux := http.NewServeMux()
	registerInputHandler(mux)
	srv := httptest.NewServer(mux)
	defer srv.Close()

	postInput(srv.URL, []browser.InputEvent{{T: 1, Type: "move", X: 10, Y: 20}, {T: 2, Type: "down", X: 10, Y: 20}})
	postInput(srv.URL, []browser.InputEvent{{T: 3, Type: "up", X: 10, Y: 20}})

	read := func(since string) (next int64, types []string) {
		resp, err := http.Get(srv.URL + "/input?since=" + since)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var body struct {
			Next   int64 `json:"next"`
			Events []struct {
				Seq  int64  `json:"seq"`
				Type string `json:"type"`
			} `json:"events"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		for _, e := range body.Events {
			types = append(types, e.Type)
		}
		return body.Next, types
	}
	if next, types := read("0"); next != 3 || len(types) != 3 || types[2] != "up" {
		t.Fatalf("next %d types %v", next, types)
	}
	if next, types := read("2"); next != 3 || len(types) != 1 || types[0] != "up" {
		t.Fatalf("since 2: next %d types %v", next, types)
	}
	if _, types := read("3"); len(types) != 0 {
		t.Fatalf("since 3: %v, want none", types)
	}
}

// A page in the driven browser can POST text/plain to the daemon without a preflight, so /input
// takes only application/json from a sender with no web Origin. The log keeps the last
// inputLogSize events and says where it now starts.
func TestInputLogRefusesPagesAndKeepsTheLastEvents(t *testing.T) {
	mux := http.NewServeMux()
	registerInputHandler(mux)
	srv := httptest.NewServer(mux)
	defer srv.Close()

	post := func(contentType, origin, body string) int {
		req, err := http.NewRequest(http.MethodPost, srv.URL+"/input", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		if contentType != "" {
			req.Header.Set("Content-Type", contentType)
		}
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp.StatusCode
	}
	const one = `[{"type":"move"}]`
	for _, c := range []struct {
		name, contentType, origin string
		want                      int
	}{
		{"local tool", "application/json", "", http.StatusNoContent},
		{"json with a charset", "application/json; charset=utf-8", "", http.StatusNoContent},
		{"page, json", "application/json", "https://shop.example", http.StatusForbidden},
		{"page, text/plain", "text/plain", "https://shop.example", http.StatusForbidden},
		{"local tool, text/plain", "text/plain", "", http.StatusUnsupportedMediaType},
		{"local tool, no content type", "", "", http.StatusUnsupportedMediaType},
	} {
		if got := post(c.contentType, c.origin, one); got != c.want {
			t.Errorf("%s: status %d, want %d", c.name, got, c.want)
		}
	}

	// Two events were accepted above; this batch overflows the log by five.
	const over = 5
	batch := "[" + strings.Repeat(`{"type":"move"},`, inputLogSize+over-1) + `{"type":"move"}]`
	if got := post("application/json", "", batch); got != http.StatusNoContent {
		t.Fatalf("big batch: status %d", got)
	}
	resp, err := http.Get(srv.URL + "/input?since=0")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var body struct {
		Next   int64 `json:"next"`
		Events []struct {
			Seq int64 `json:"seq"`
		} `json:"events"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	const wantNext = 2 + inputLogSize + over
	if body.Next != wantNext || len(body.Events) != inputLogSize {
		t.Fatalf("next %d with %d events, want next %d with %d", body.Next, len(body.Events), wantNext, inputLogSize)
	}
	if first := body.Events[0].Seq; first != wantNext-inputLogSize {
		t.Fatalf("log starts at seq %d, want %d", first, wantNext-inputLogSize)
	}
}
