package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/sightmap/sightmap/go/browser"
)

const watchFixturePage = `<!doctype html><html><body>
<button data-component="Add" id="add">Add</button>
<input data-component="Name" id="name" aria-label="Name">
<ul id="list"></ul>
<script>
let n = 0;
document.getElementById("add").onclick = () => {
  const li = document.createElement("li");
  li.setAttribute("data-component", "Item");
  li.setAttribute("data-n", String(++n));
  li.textContent = "item " + n;
  document.getElementById("list").appendChild(li);
};
</script>
</body></html>`

const watchFixtureCorpus = `version: 1
views:
  - name: Home
    route: /
    components:
      - name: Add
        selector: '[data-component="Add"]'
      - name: Name
        selector: '[data-component="Name"]'
      - name: Head
        selector: '[data-component="Head"]'
      - name: Item
        selector: '[data-component="Item"]'
        properties:
          - name: n
            extract: { from: dom.attr, path: data-n }
`

// lineBuffer collects what watchLoop writes, a line at a time.
type lineBuffer struct {
	mu    sync.Mutex
	lines []map[string]any
	raw   []string
}

func (b *lineBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, l := range strings.Split(strings.TrimRight(string(p), "\n"), "\n") {
		var m map[string]any
		if err := json.Unmarshal([]byte(l), &m); err != nil {
			return 0, fmt.Errorf("not JSON: %q", l)
		}
		b.lines = append(b.lines, m)
		b.raw = append(b.raw, l)
	}
	return len(p), nil
}

// samples returns the rows of every sample of query so far, as JSON.
func (b *lineBuffer) samples(query string) []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	var out []string
	for _, m := range b.lines {
		if m["query"] == query {
			rb, _ := json.Marshal(m["rows"])
			out = append(out, string(rb))
		}
	}
	return out
}

func waitWatch(t *testing.T, what string, ok func() bool) {
	t.Helper()
	deadline := time.Now().Add(8 * time.Second)
	for !ok() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// watchChrome is a headless Chrome with one tab, served by a test server, and
// two connections to it: the test's own, and one for the watch, as the command
// opens its own.
type watchChrome struct {
	ctx    context.Context
	conn   *browser.CDPConn // the test's hand on the page
	wconn  *browser.CDPConn // the watch's
	corpus string
}

// startWatchChrome skips unless SIGHTMAP_CHROME_E2E=1 (it uses FindChrome, or
// SIGHTMAP_CHROME), and opens the tab on startPath of handler's server.
func startWatchChrome(t *testing.T, handler http.Handler, startPath string) *watchChrome {
	t.Helper()
	if os.Getenv("SIGHTMAP_CHROME_E2E") == "" {
		t.Skip("set SIGHTMAP_CHROME_E2E=1 to run against a real Chrome")
	}
	bin := os.Getenv("SIGHTMAP_CHROME")
	if bin == "" {
		var err error
		if bin, err = browser.FindChrome(); err != nil {
			t.Skip(err)
		}
	}
	profile, err := os.MkdirTemp("", "sightmap-watch-")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(bin, "--headless=new", "--no-first-run", "--no-default-browser-check",
		"--disable-gpu", "--no-sandbox", "--remote-debugging-port=0", "--user-data-dir="+profile, "about:blank")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_, _ = cmd.Process.Wait()
		_ = os.RemoveAll(profile)
	})
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	t.Cleanup(cancel)
	var addr string
	for addr == "" {
		if ctx.Err() != nil {
			t.Fatal("Chrome never wrote its DevToolsActivePort")
		}
		if b, err := os.ReadFile(filepath.Join(profile, "DevToolsActivePort")); err == nil {
			if port, _, ok := strings.Cut(string(b), "\n"); ok && port != "" {
				addr = "127.0.0.1:" + port
			}
		}
		time.Sleep(100 * time.Millisecond)
	}

	corpus := t.TempDir()
	if err := os.WriteFile(filepath.Join(corpus, "app.yaml"), []byte(watchFixtureCorpus), 0o644); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	var conn *browser.CDPConn
	for conn == nil {
		if ctx.Err() != nil {
			t.Fatal("Chrome's CDP endpoint never came up")
		}
		if _, c, err := browser.CreateTab(ctx, addr, ""); err == nil {
			conn = c
		} else {
			time.Sleep(200 * time.Millisecond)
		}
	}
	t.Cleanup(func() { conn.Close() })
	if err := browser.NavigateAndWaitIdle(ctx, conn, srv.URL+startPath, 5*time.Second); err != nil {
		t.Fatal(err)
	}
	// The watch gets its own connection, as the command does.
	wconn, err := browser.Connect(addr, "")
	if err != nil {
		// Two tabs (about:blank and ours): connect to ours by target ID.
		id, _ := browser.TargetID(ctx, conn)
		if wconn, err = browser.ConnectTab(ctx, addr, id); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() { wconn.Close() })
	return &watchChrome{ctx: ctx, conn: conn, wconn: wconn, corpus: corpus}
}

// TestBrowserWatchChrome runs `watch` against a real Chrome: a button adds a
// row and an input's .value changes, and each change must arrive as a sample.
//
// Opt-in: SIGHTMAP_CHROME_E2E=1 (uses FindChrome, or SIGHTMAP_CHROME).
func TestBrowserWatchChrome(t *testing.T) {
	c := startWatchChrome(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, watchFixturePage)
	}), "/")
	ctx, conn, wconn, corpus := c.ctx, c.conn, c.wconn, c.corpus

	out := &lineBuffer{}
	wctx, wcancel := context.WithCancel(ctx)
	done := make(chan error, 1)
	go func() {
		done <- watchLoop(wctx, wconn, corpus, []string{"Item", "Name"}, map[string][]string{"Item": {"n", "text"}, "Name": {"value"}}, 250*time.Millisecond, out)
	}()

	// The first read: every query, the list empty.
	waitWatch(t, "the first samples", func() bool { return len(out.samples("Item")) >= 1 && len(out.samples("Name")) >= 1 })
	if got := out.samples("Item")[0]; got != `[]` {
		t.Fatalf("first Item sample = %s, want []", got)
	}

	// A button adds a row: [] -> [row].
	if _, err := browser.EvalJSON(ctx, conn, `document.getElementById("add").click(), true`); err != nil {
		t.Fatal(err)
	}
	waitWatch(t, "the added row", func() bool { return len(out.samples("Item")) >= 2 })
	if got := out.samples("Item")[1]; got != `[{"n":"1","text":"item 1"}]` {
		t.Fatalf("Item sample 2 = %s", got)
	}

	// Typing changes .value, which no mutation record shows.
	if _, err := browser.EvalJSON(ctx, conn, `document.getElementById("name").focus(), true`); err != nil {
		t.Fatal(err)
	}
	if err := browser.TypeText(ctx, conn, "hi"); err != nil {
		t.Fatal(err)
	}
	waitWatch(t, "the typed value", func() bool {
		s := out.samples("Name")
		return len(s) > 0 && strings.Contains(s[len(s)-1], `"value":"hi"`)
	})
	// The row query did not change, so it printed nothing more.
	if n := len(out.samples("Item")); n != 2 {
		t.Fatalf("Item printed %d samples, want 2 (it did not change): %v", n, out.samples("Item"))
	}

	// A reload is a new document: everything is printed again.
	before := len(out.samples("Item"))
	if _, err := browser.EvalJSON(ctx, conn, `location.reload(), true`); err != nil {
		t.Fatal(err)
	}
	waitWatch(t, "the re-emitted sample", func() bool { return len(out.samples("Item")) > before })
	if s := out.samples("Item"); s[len(s)-1] != `[]` {
		t.Fatalf("after reload Item = %s, want []", s[len(s)-1])
	}

	wcancel()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	out.mu.Lock()
	defer out.mu.Unlock()
	if first := out.lines[0]; first["start"] != true {
		t.Fatalf("first line = %v", first)
	}
	last := out.lines[len(out.lines)-1]
	if last["end"] != true {
		t.Fatalf("last line = %v", last)
	}
	// The end names the last successful read, which is no later than the end.
	if l, ok := last["last"].(float64); !ok || l <= 0 || l > last["at"].(float64) {
		t.Fatalf("end line = %v, want last <= at", last)
	}
	// One read, one at: the first two samples (both queries) share it.
	if out.lines[1]["at"] != out.lines[2]["at"] {
		t.Fatalf("first read's samples differ in at: %v %v", out.lines[1], out.lines[2])
	}
	// Marks: the first read is fresh without prev; ordinary changes carry
	// neither; the batch after the reload is fresh, with prev, one at for both.
	var fresh []map[string]any
	for _, m := range out.lines {
		_, hasFresh := m["fresh"]
		_, hasPrev := m["prev"]
		switch {
		case m["query"] == nil:
		case hasFresh:
			if m["fresh"] != true {
				t.Fatalf("fresh must be true or absent: %v", m)
			}
			fresh = append(fresh, m)
		case hasPrev:
			t.Fatalf("prev without fresh: %v", m)
		}
	}
	if len(fresh) != 4 {
		t.Fatalf("want 4 fresh samples (2 queries x first read and reload), got %d: %v", len(fresh), fresh)
	}
	if _, has := fresh[0]["prev"]; has || fresh[0]["at"] != fresh[1]["at"] {
		t.Fatalf("first batch = %v %v: want one at, no prev", fresh[0], fresh[1])
	}
	re0, re1 := fresh[2], fresh[3]
	if re0["at"] != re1["at"] || re0["prev"] != re1["prev"] || re0["prev"] == nil {
		t.Fatalf("reload batch = %v %v: want one at and one prev", re0, re1)
	}
	if re0["prev"].(float64) > re0["at"].(float64) {
		t.Fatalf("prev %v is after at %v", re0["prev"], re0["at"])
	}
	if len(out.lines) < 5 {
		t.Fatalf("too few lines: %v", out.raw)
	}
	for _, m := range out.lines {
		if m["gap"] == true {
			t.Logf("gap during the reload: %v", m["reason"])
		}
	}
}

// bfcachePage is a page whose Item row is the same on both pages (so a Back
// prints nothing under the old rule) and whose Head row differs. pageshow
// records whether the page came back from the back/forward cache.
func bfcachePage(head string) string {
	return `<!doctype html><html><body>
<h1 data-component="Head">` + head + `</h1>
<ul><li data-component="Item" data-n="1">same row</li></ul>
<script>
window.__pageshows = [];
addEventListener("pageshow", (e) => window.__pageshows.push(e.persisted));
</script>
</body></html>`
}

// TestBrowserWatchChromeBackForwardCache: page A, then page B, then Back. Chrome
// restores A from the back/forward cache with its window, and so its in-page
// observer, intact, so nothing is "installed fresh"; the observer's id is what
// says the document is not the one last read. The Back must print a fresh
// batch with prev (every query, though Item's rows equal what B last printed),
// and so must Forward.
//
// Whether the restore really came from the cache is read back from the page
// (pageshow's persisted flag) and logged; the assertions hold either way (a
// restore Chrome did not take from the cache is a new document, fresh too), but
// only a run that logs "restored from the back/forward cache" exercised the
// path this test is for.
func TestBrowserWatchChromeBackForwardCache(t *testing.T) {
	c := startWatchChrome(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		// Both pages are the corpus's "/" view, told apart by the query.
		if r.URL.Query().Get("p") == "b" {
			fmt.Fprint(w, bfcachePage("B"))
		} else {
			fmt.Fprint(w, bfcachePage("A"))
		}
	}), "/?p=a")
	ctx := c.ctx

	out := &lineBuffer{}
	wctx, wcancel := context.WithCancel(ctx)
	done := make(chan error, 1)
	go func() {
		done <- watchLoop(wctx, c.wconn, c.corpus, []string{"Item", "Head"}, map[string][]string{"Item": {"n", "text"}, "Head": {"text"}}, 250*time.Millisecond, out)
	}()
	waitWatch(t, "the first batch", func() bool { return len(out.samples("Head")) >= 1 })

	// step runs act, waits for one more sample of each query, and returns the latest of each.
	step := func(what string, act func()) (item, head map[string]any) {
		t.Helper()
		before := len(out.samples("Head"))
		act()
		waitWatch(t, what, func() bool { return len(out.samples("Head")) > before && len(out.samples("Item")) > before })
		out.mu.Lock()
		defer out.mu.Unlock()
		for i := len(out.lines) - 1; i >= 0; i-- {
			switch out.lines[i]["query"] {
			case "Head":
				if head == nil {
					head = out.lines[i]
				}
			case "Item":
				if item == nil {
					item = out.lines[i]
				}
			}
		}
		return item, head
	}
	wantFresh := func(what string, item, head map[string]any) {
		t.Helper()
		for _, m := range []map[string]any{item, head} {
			if m["fresh"] != true || m["prev"] == nil {
				t.Fatalf("%s: want a fresh sample with prev, got %v", what, m)
			}
		}
		if item["at"] != head["at"] || item["prev"] != head["prev"] {
			t.Fatalf("%s: one batch wants one at and one prev: %v %v", what, item, head)
		}
		if item["prev"].(float64) > item["at"].(float64) {
			t.Fatalf("%s: prev is after at: %v", what, item)
		}
	}

	// A -> B: a new document, whatever the cache does.
	item, head := step("page B", func() {
		if _, err := browser.EvalJSON(ctx, c.conn, `location.href = "/?p=b", true`); err != nil {
			t.Fatal(err)
		}
	})
	wantFresh("A to B", item, head)
	if got, _ := json.Marshal(head["rows"]); string(got) != `[{"text":"B"}]` {
		t.Fatalf("on B, Head = %s", got)
	}

	// Back: A, from the cache if Chrome keeps it. Item's rows equal B's.
	item, head = step("Back to A", func() {
		if _, err := browser.EvalJSON(ctx, c.conn, `history.back(), true`); err != nil {
			t.Fatal(err)
		}
	})
	wantFresh("Back to A", item, head)
	if got, _ := json.Marshal(head["rows"]); string(got) != `[{"text":"A"}]` {
		t.Fatalf("after Back, Head = %s", got)
	}
	if got, _ := json.Marshal(item["rows"]); string(got) != `[{"n":"1","text":"same row"}]` {
		t.Fatalf("after Back, Item = %s", got)
	}
	// pageshow ran on A's first load and again on the restore: [false, true]
	// when it came from the cache, and a restore that was a reload has just [false].
	raw, err := browser.EvalJSON(ctx, c.conn, `JSON.stringify(window.__pageshows)`)
	if err != nil {
		t.Fatal(err)
	}
	var shows string
	_ = json.Unmarshal(raw, &shows)
	if strings.Contains(shows, "true") {
		t.Logf("page A was restored from the back/forward cache (pageshow.persisted = %s)", shows)
	} else {
		t.Logf("page A was NOT restored from the back/forward cache here (pageshow.persisted = %s): the back/forward cache path was not exercised", shows)
	}

	// Forward: B, with the same rows again for Item.
	item, head = step("Forward to B", func() {
		if _, err := browser.EvalJSON(ctx, c.conn, `history.forward(), true`); err != nil {
			t.Fatal(err)
		}
	})
	wantFresh("Forward to B", item, head)

	wcancel()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}
