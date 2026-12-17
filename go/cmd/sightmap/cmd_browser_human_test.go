package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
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
