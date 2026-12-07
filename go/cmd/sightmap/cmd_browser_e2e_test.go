package main

// Real-Chrome tests of the browser state commands (get, expect, ...), run as
// the CLI runs them: a headless Chrome, a small fixture site and a corpus on
// disk, with the command's own stdout captured. Opt-in: SIGHTMAP_CHROME_E2E=1
// (Chrome from SIGHTMAP_CHROME, or browser.FindChrome).

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/sightmap/sightmap/go/browser"
)

// e2eSession is a headless Chrome with one tab and the corpus its commands read.
type e2eSession struct {
	t    *testing.T
	addr string // CDP address
	tab  string // target id of the tab commands drive
	dir  string // the corpus directory (--sightmap-dir)
	site string // the fixture site's base URL
	conn *browser.CDPConn
}

// newE2ESession starts Chrome, serves site's handler, writes corpus as
// .sightmap/app.yaml and opens a tab on the site's root. Skips unless
// SIGHTMAP_CHROME_E2E is set.
func newE2ESession(t *testing.T, site http.Handler, corpus string) *e2eSession {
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
	srv := httptest.NewServer(site)
	t.Cleanup(srv.Close)

	dir := filepath.Join(t.TempDir(), ".sightmap")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "app.yaml"), []byte(corpus), 0o644); err != nil {
		t.Fatal(err)
	}

	// Not t.TempDir: Chrome's helper processes can still be writing the profile
	// when cleanup runs.
	profile, err := os.MkdirTemp("", "sightmap-e2e-")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(bin, "--headless=new", "--no-first-run", "--no-default-browser-check",
		"--disable-gpu", "--no-sandbox", "--window-size=900,700",
		"--remote-debugging-port=0", "--user-data-dir="+profile, "about:blank")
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
		if addr == "" {
			time.Sleep(100 * time.Millisecond)
		}
	}
	s := &e2eSession{t: t, addr: addr, dir: dir, site: srv.URL}
	for {
		if ctx.Err() != nil {
			t.Fatal("Chrome's CDP endpoint never came up")
		}
		id, conn, err := browser.CreateTab(ctx, addr, "")
		if err == nil {
			s.tab, s.conn = id, conn
			t.Cleanup(func() { conn.Close() })
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	s.navigate("/")
	return s
}

// withDaemon gives the session what `browser start` runs beside Chrome: the
// network and console collector, served on the devtools endpoints that
// `network` and `expect --request` read through the session file. Call it
// before the page makes the requests a test cares about; navigate reloads the
// tab, so a page that loaded earlier is requested again once the collector is
// attached.
func (s *e2eSession) withDaemon() {
	s.t.Helper()
	col := browser.NewCollector(s.addr)
	var ptr atomic.Pointer[browser.Collector]
	mux := http.NewServeMux()
	registerDevtoolsHandlers(mux, &ptr, s.dir)
	srv := httptest.NewServer(mux)
	s.t.Cleanup(srv.Close)
	port := 0
	fmt.Sscanf(srv.URL[strings.LastIndex(srv.URL, ":")+1:], "%d", &port)
	col.IgnoreServerPort(port)
	col.Start()
	ptr.Store(col)
	s.t.Cleanup(col.Stop)
	cdpPort := 0
	fmt.Sscanf(s.addr[strings.LastIndex(s.addr, ":")+1:], "%d", &cdpPort)
	if err := browser.WriteSessionInfo(s.dir, browser.SessionInfo{Port: cdpPort, ServerPort: port}); err != nil {
		s.t.Fatal(err)
	}
	// Wait for the collector to attach to the tab: it polls the tab list.
	deadline := time.Now().Add(15 * time.Second)
	for {
		s.eval(`fetch('/__probe').catch(() => 0); 1`)
		time.Sleep(300 * time.Millisecond)
		if reqs, _ := col.Network(browser.NetworkFilter{URLSubstr: "/__probe", Tab: s.tab}); len(reqs) > 0 {
			return
		}
		if time.Now().After(deadline) {
			s.t.Fatal("the collector never attached to the tab")
		}
	}
}

// navigate loads path on the fixture site and waits for the load event.
func (s *e2eSession) navigate(path string) {
	s.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := browser.NavigateAndWait(ctx, s.conn, s.site+path); err != nil {
		s.t.Fatal(err)
	}
}

// eval runs a script in the page, for setting up or poking state the way an
// app's own code would.
func (s *e2eSession) eval(script string) string {
	s.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	raw, err := browser.EvalJSON(ctx, s.conn, script)
	if err != nil {
		s.t.Fatal(err)
	}
	return string(raw)
}

// run runs one browser subcommand (the function a `run` step would call) with
// the session's flags added, and returns what it printed to stdout and stderr.
func (s *e2eSession) run(fn func([]string) error, args ...string) (stdout, stderr string, err error) {
	s.t.Helper()
	args = append(args, "--addr", s.addr, "--tab", s.tab, "--sightmap-dir", s.dir)
	return capture(func() error { return fn(args) })
}

// capture runs f with os.Stdout and os.Stderr redirected, as the commands print
// straight to them. Not safe for parallel tests.
var captureMu sync.Mutex

func capture(f func() error) (stdout, stderr string, err error) {
	captureMu.Lock()
	defer captureMu.Unlock()
	oldOut, oldErr := os.Stdout, os.Stderr
	ro, wo, _ := os.Pipe()
	re, we, _ := os.Pipe()
	os.Stdout, os.Stderr = wo, we
	outCh, errCh := make(chan string), make(chan string)
	go func() { b, _ := io.ReadAll(ro); outCh <- string(b) }()
	go func() { b, _ := io.ReadAll(re); errCh <- string(b) }()
	err = f()
	wo.Close()
	we.Close()
	os.Stdout, os.Stderr = oldOut, oldErr
	return <-outCh, <-errCh, err
}

// staticSite serves one HTML page at / and 404s the rest.
func staticSite(html string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, html)
	})
}

// corpusOf builds a corpus from component names, each selected by its
// data-component attribute. Two views, for / and for every other path, so a test
// can move between pages of the fixture.
func corpusOf(names ...string) string {
	var b strings.Builder
	b.WriteString("version: 1\nviews:\n")
	for _, route := range []string{"/", "/*"} {
		fmt.Fprintf(&b, "  - name: View%d\n    route: %s\n    components:\n", len(route), route)
		for _, n := range names {
			fmt.Fprintf(&b, "      - {name: %s, selector: '[data-component=\"%s\"]'}\n", n, n)
		}
	}
	return b.String()
}

func writeFile(path, content string) error { return os.WriteFile(path, []byte(content), 0o644) }
