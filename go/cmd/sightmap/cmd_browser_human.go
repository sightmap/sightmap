// --human: human-like pointer, scroll and typing for the input commands. The
// session daemon keeps where the pointer was left, since each command is its own
// process and Chrome cannot report the mouse position.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"net/http"
	"sync"
	"time"

	"github.com/sightmap/sightmap/go/browser"
)

// humanFlags are --human and --seed, shared by the commands that send input.
type humanFlags struct {
	on   *bool
	seed *int64
}

func addHumanFlags(fs *flag.FlagSet) humanFlags {
	return humanFlags{
		on:   fs.Bool("human", false, "Move, scroll and type like a person: a curved, eased pointer path to a point inside the target, a held click, eased scrolling, a typing rhythm"),
		seed: fs.Int64("seed", 0, "Seed for --human's randomness, so a run can be repeated (0: from the clock)"),
	}
}

// start turns human-like input on for conn when --human was given, starting the
// pointer where the last command left it. The returned function records where it
// ended; call it when the command is done (it is a no-op without --human).
func (f humanFlags) start(conn *browser.CDPConn, sightmapDir string) func() {
	if !*f.on {
		return func() {}
	}
	seed := *f.seed
	if seed == 0 {
		seed = time.Now().UnixNano()
	}
	base, err := daemonBaseURL(sightmapDir)
	var cursor *browser.Point
	if err == nil {
		cursor = getCursor(base)
	}
	h := browser.NewHuman(seed, cursor)
	conn.SetHuman(h)
	return func() {
		if p, ok := h.Cursor(); ok && base != "" {
			putCursor(base, p)
		}
	}
}

var cursorClient = &http.Client{Timeout: 2 * time.Second}

func getCursor(base string) *browser.Point {
	resp, err := cursorClient.Get(base + "/cursor")
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil
	}
	var p browser.Point
	if json.NewDecoder(resp.Body).Decode(&p) != nil {
		return nil
	}
	return &p
}

func putCursor(base string, p browser.Point) {
	b, _ := json.Marshal(p)
	req, err := http.NewRequest(http.MethodPut, base+"/cursor", bytes.NewReader(b))
	if err != nil {
		return
	}
	if resp, err := cursorClient.Do(req); err == nil {
		resp.Body.Close()
	}
}

// registerCursorHandler serves /cursor on the session daemon: GET answers where
// the pointer was last left (404 before any --human command), PUT records it. It
// lives as long as the browser session does.
func registerCursorHandler(mux *http.ServeMux) {
	var mu sync.Mutex
	var cur *browser.Point
	mux.HandleFunc("/cursor", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			mu.Lock()
			p := cur
			mu.Unlock()
			if p == nil {
				http.Error(w, "no cursor position yet", http.StatusNotFound)
				return
			}
			writeJSON(w, p)
		case http.MethodPut:
			var p browser.Point
			if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&p); err != nil {
				http.Error(w, "bad cursor: "+err.Error(), http.StatusBadRequest)
				return
			}
			mu.Lock()
			cur = &p
			mu.Unlock()
			w.WriteHeader(http.StatusNoContent)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})
}
