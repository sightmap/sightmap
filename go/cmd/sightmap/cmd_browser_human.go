// --human: human-like pointer, scroll and typing for the input commands. The
// session daemon keeps where the pointer was left, since each command is its own
// process and Chrome cannot report the mouse position.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"mime"
	"net/http"
	"strconv"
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
	var sink *inputSink
	if base != "" {
		sink = newInputSink(base)
		h.OnInput = sink.add
	}
	conn.SetHuman(h)
	return func() {
		if sink != nil {
			sink.close()
		}
		if p, ok := h.Cursor(); ok && base != "" {
			putCursor(base, p)
		}
	}
}

// inputSink posts a --human command's input events to the session daemon's /input log as they
// happen, a batch about every 100 ms, so a viewer can draw the pointer nearly live. It never
// blocks the action: events past a full buffer are dropped.
type inputSink struct {
	base string
	ch   chan browser.InputEvent
	done chan struct{}
}

func newInputSink(base string) *inputSink {
	s := &inputSink{base: base, ch: make(chan browser.InputEvent, 4096), done: make(chan struct{})}
	go s.run()
	return s
}

func (s *inputSink) add(e browser.InputEvent) {
	select {
	case s.ch <- e:
	default:
	}
}

func (s *inputSink) run() {
	defer close(s.done)
	tick := time.NewTicker(100 * time.Millisecond)
	defer tick.Stop()
	var batch []browser.InputEvent
	flush := func() {
		if len(batch) > 0 {
			postInput(s.base, batch)
			batch = batch[:0]
		}
	}
	for {
		select {
		case e, ok := <-s.ch:
			if !ok {
				flush()
				return
			}
			batch = append(batch, e)
		case <-tick.C:
			flush()
		}
	}
}

// close sends what is left and waits for it, a second at most.
func (s *inputSink) close() {
	close(s.ch)
	select {
	case <-s.done:
	case <-time.After(time.Second):
	}
}

func postInput(base string, events []browser.InputEvent) {
	b, _ := json.Marshal(events)
	if resp, err := cursorClient.Post(base+"/input", "application/json", bytes.NewReader(b)); err == nil {
		resp.Body.Close()
	}
}

// inputLogSize is how many input events the daemon keeps; older ones are dropped.
const inputLogSize = 20000

// registerInputHandler serves /input on the session daemon, the log of what --human commands sent:
// POST appends a JSON array of events, GET ?since=N answers {"next": M, "events": [...]}, the
// events numbered N up to M (each with its number as "seq"). A since older than the log starts at
// its oldest event. Nothing is logged without --human, and nothing is injected into the page.
// POST refuses web pages (Origin) and any body that is not application/json, as /capture does.
func registerInputHandler(mux *http.ServeMux) {
	type logged struct {
		Seq int64 `json:"seq"`
		browser.InputEvent
	}
	var mu sync.Mutex
	var log []logged
	var next int64
	mux.HandleFunc("/input", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			// Refuse what a page in the driven browser could send: a cross-origin POST with a
			// text/plain body skips the CORS preflight, and the driven site is not trusted to write
			// the log a viewer draws the pointer from (see registerCaptureHandler).
			if fromWebPage(r) {
				http.Error(w, "input is for local tools, not web pages", http.StatusForbidden)
				return
			}
			if ct, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); ct != "application/json" {
				http.Error(w, "want Content-Type: application/json", http.StatusUnsupportedMediaType)
				return
			}
			var in []browser.InputEvent
			if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<20)).Decode(&in); err != nil {
				http.Error(w, "bad input events: "+err.Error(), http.StatusBadRequest)
				return
			}
			mu.Lock()
			for _, e := range in {
				log = append(log, logged{Seq: next, InputEvent: e})
				next++
			}
			if over := len(log) - inputLogSize; over > 0 {
				log = append(log[:0:0], log[over:]...)
			}
			mu.Unlock()
			w.WriteHeader(http.StatusNoContent)
		case http.MethodGet:
			since, _ := strconv.ParseInt(r.URL.Query().Get("since"), 10, 64)
			mu.Lock()
			out := []logged{}
			for _, e := range log {
				if e.Seq >= since {
					out = append(out, e)
				}
			}
			n := next
			mu.Unlock()
			writeJSON(w, map[string]any{"next": n, "events": out})
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})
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
