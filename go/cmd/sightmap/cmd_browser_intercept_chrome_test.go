package main

// `browser intercept` end to end: the built binary starts a real detached
// session, a page's fetch() meets the rules, and the commands are driven both
// directly and as `browser run` steps.
//
// Opt-in: SIGHTMAP_CHROME_E2E=1 (uses FindChrome, or SIGHTMAP_CHROME). The
// session's profile is made under $TMPDIR, so point that somewhere disposable.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const icptCorpus = `version: 1
requests:
  - name: ListTodos
    route: /api/todos
    method: GET
  - name: AddTodo
    route: /api/todos
    method: POST
  - name: ToggleTodo
    route: /api/todos/:id
    method: PATCH
`

const icptE2EPage = `<!doctype html><html><head><title>todos</title></head><body>todos
<script>
window.call = async (method, path) => {
  const t0 = performance.now();
  try {
    const r = await fetch(path, {method});
    return {status: r.status, body: await r.text(), ms: Math.round(performance.now() - t0)};
  } catch (e) { return {error: String(e), ms: Math.round(performance.now() - t0)}; }
};
</script></body></html>`

type icptE2E struct {
	t    *testing.T
	bin  string
	dir  string // the corpus dir, which keys the session
	hits atomic.Int32
	url  string
}

type seenByPage struct {
	Status int    `json:"status"`
	Body   string `json:"body"`
	Error  string `json:"error"`
	Ms     int    `json:"ms"`
}

func newIcptE2E(t *testing.T) *icptE2E {
	t.Helper()
	if os.Getenv("SIGHTMAP_CHROME_E2E") == "" {
		t.Skip("set SIGHTMAP_CHROME_E2E=1 to run against a real Chrome")
	}
	e := &icptE2E{t: t}

	bin := filepath.Join(t.TempDir(), "sightmap")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build sightmap: %v\n%s", err, out)
	}
	e.bin = bin

	mux := http.NewServeMux()
	page := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, icptE2EPage)
	}
	mux.HandleFunc("/", page)
	mux.HandleFunc("/second", page)
	mux.HandleFunc("/api/todos", func(w http.ResponseWriter, r *http.Request) {
		e.hits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodPost {
			w.WriteHeader(http.StatusCreated)
		}
		io.WriteString(w, `{"ok":true}`)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	e.url = srv.URL

	// Not t.TempDir: Chrome's helpers can still be writing the profile at cleanup.
	work, err := os.MkdirTemp("", "sightmap-icpt-")
	if err != nil {
		t.Fatal(err)
	}
	e.dir = filepath.Join(work, ".sightmap")
	if err := os.MkdirAll(e.dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(e.dir, "requests.yaml"), []byte(icptCorpus), 0o644); err != nil {
		t.Fatal(err)
	}
	profile := filepath.Join(work, "profile")

	args := []string{"browser", "start", "--detach", "--headless", "--port", "0", "--cdp-port", "0",
		"--profile", profile, "--sightmap-dir", e.dir, "--log-file", filepath.Join(work, "daemon.log"),
		"--chrome-flag=--no-sandbox", "--url", srv.URL + "/"}
	if out, err := e.run(args...); err != nil {
		t.Fatalf("browser start: %v\n%s", err, out)
	}
	t.Cleanup(func() {
		// Only this test's own session: --sightmap-dir keys it, and the profile is ours.
		e.run("browser", "stop", "--sightmap-dir", e.dir)
		os.RemoveAll(work)
	})
	// start returns once the session file is written, which is before the daemon
	// has navigated the new-tab page to --url, and the new-tab page is not a
	// content tab: wait for the app's page to be the one open.
	for deadline := time.Now().Add(30 * time.Second); ; time.Sleep(200 * time.Millisecond) {
		out, _, err := e.runSplit("", "browser", "eval", "location.href", "--sightmap-dir", e.dir)
		if err == nil && strings.Contains(out, srv.URL) {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("the session never showed %s (last: %q, %v)", srv.URL, out, err)
		}
	}
	return e
}

// run executes the binary, returning stdout and stderr apart.
func (e *icptE2E) run(args ...string) (string, error) {
	out, errOut, err := e.runSplit("", args...)
	return out + errOut, err
}

func (e *icptE2E) runSplit(stdin string, args ...string) (stdout, stderr string, err error) {
	cmd := exec.Command(e.bin, args...)
	cmd.Stdin = strings.NewReader(stdin) // never the terminal
	var so, se bytes.Buffer
	cmd.Stdout, cmd.Stderr = &so, &se
	done := make(chan error, 1)
	if err := cmd.Start(); err != nil {
		return "", "", err
	}
	go func() { done <- cmd.Wait() }()
	select {
	case err = <-done:
	case <-time.After(90 * time.Second):
		cmd.Process.Kill()
		err = fmt.Errorf("timed out: sightmap %s", strings.Join(args, " "))
	}
	return so.String(), se.String(), err
}

// b runs a `browser` subcommand against this test's session.
func (e *icptE2E) b(args ...string) string {
	e.t.Helper()
	out, errOut, err := e.runSplit("", append(append([]string{"browser"}, args...), "--sightmap-dir", e.dir)...)
	if err != nil {
		e.t.Fatalf("browser %s: %v\n%s%s", strings.Join(args, " "), err, out, errOut)
	}
	return out
}

func (e *icptE2E) call(method, path string) seenByPage {
	e.t.Helper()
	out := e.b("eval", fmt.Sprintf(`call(%q, %q)`, method, path))
	var r seenByPage
	if err := json.Unmarshal([]byte(strings.TrimSpace(out)), &r); err != nil {
		e.t.Fatalf("eval output %q: %v", out, err)
	}
	return r
}

func (e *icptE2E) network() []map[string]any {
	e.t.Helper()
	out, _, err := e.runSplit("", "network", "list", "--type", "Fetch", "--sightmap-dir", e.dir)
	if err != nil {
		e.t.Fatal(err)
	}
	_ = out
	raw, err := devtoolsGet(e.dir, "/devtools/network", nil)
	if err != nil {
		e.t.Fatal(err)
	}
	var res struct {
		Entries []map[string]any `json:"entries"`
	}
	if err := json.Unmarshal(raw, &res); err != nil {
		e.t.Fatal(err)
	}
	return res.Entries
}

func TestBrowserInterceptCommands_Chrome(t *testing.T) {
	e := newIcptE2E(t)

	// add prints just the id, so a script can keep it.
	id := strings.TrimSpace(e.b("intercept", "add", "AddTodo", "--status", "500"))
	if !strings.HasPrefix(id, "icpt-") {
		t.Fatalf("add printed %q, want a rule id", id)
	}

	// A fetch to the named route answers 500 and the page sees it.
	hits := e.hits.Load()
	if r := e.call("POST", "/api/todos"); r.Status != 500 || r.Body != `{"error":"Internal Server Error"}` {
		t.Fatalf("POST /api/todos: page saw %+v, want the injected 500", r)
	}
	if e.hits.Load() != hits {
		t.Error("the failed request reached the server")
	}
	// ListTodos shares the route but not the method: untouched.
	if r := e.call("GET", "/api/todos"); r.Status != 200 || r.Body != `{"ok":true}` {
		t.Errorf("GET /api/todos: page saw %+v, want the server's answer", r)
	}

	// The network log shows the status the page saw, and marks it.
	var post map[string]any
	deadline := time.Now().Add(10 * time.Second)
	for post == nil && time.Now().Before(deadline) {
		for _, en := range e.network() {
			if en["method"] == "POST" && en["status"] == float64(500) {
				post = en
			}
		}
		if post == nil {
			time.Sleep(100 * time.Millisecond)
		}
	}
	if post == nil {
		t.Fatalf("network log never showed the POST at 500: %v", e.network())
	}
	if post["intercepted"] != true {
		t.Errorf("POST entry = %v, want intercepted: true", post)
	}
	if m, _ := post["matches"].([]any); len(m) != 1 || m[0] != "AddTodo" {
		t.Errorf("POST entry matches = %v, want [AddTodo]", post["matches"])
	}
	for _, en := range e.network() {
		if en["method"] == "GET" && en["resourceType"] == "Fetch" && en["intercepted"] == true {
			t.Errorf("an untouched GET is marked intercepted: %v", en)
		}
	}
	list, _, _ := e.runSplit("", "network", "list", "--type", "Fetch", "--sightmap-dir", e.dir)
	if !strings.Contains(list, "[AddTodo]") || !strings.Contains(list, "→ 500 Internal Server Error (Fetch, intercepted)") {
		t.Errorf("network list should show the intercepted 500:\n%s", list)
	}

	// list shows the rule with its hits; clear removes it.
	if out := e.b("intercept", "list"); !strings.Contains(out, id) || !strings.Contains(out, "POST /api/todos") || !strings.Contains(out, "answer 500") || !strings.Contains(out, "hits 1") {
		t.Errorf("list:\n%s", out)
	}
	e.b("intercept", "clear", id)
	if out := e.b("intercept", "list"); !strings.Contains(out, "No intercept rules") {
		t.Errorf("list after clear:\n%s", out)
	}
	if r := e.call("POST", "/api/todos"); r.Status != 201 {
		t.Errorf("after clear the page saw %+v, want the server's 201", r)
	}
	// Clearing a rule that is not there says so, naming the way to look.
	if out, err := e.run("browser", "intercept", "clear", "icpt-99", "--sightmap-dir", e.dir); err == nil || !strings.Contains(out, "browser intercept list") {
		t.Errorf("clear of an unknown id: err=%v\n%s", err, out)
	}
}

func TestBrowserInterceptDelayAndTimes_Chrome(t *testing.T) {
	e := newIcptE2E(t)

	e.b("intercept", "add", "ListTodos", "--delay", "800")
	r := e.call("GET", "/api/todos")
	if r.Status != 200 || r.Body != `{"ok":true}` || r.Ms < 750 {
		t.Errorf("delayed GET: page saw %+v, want the real answer after >= 800ms", r)
	}
	e.b("intercept", "clear")

	// --times 1: the first request only. Rules survive a navigation, too.
	e.b("intercept", "add", "AddTodo", "--status", "503", "--times", "1")
	e.b("navigate", e.url+"/second")
	first, second := e.call("POST", "/api/todos"), e.call("POST", "/api/todos")
	if first.Status != 503 || second.Status != 201 {
		t.Errorf("--times 1 after a navigation: first %+v, second %+v; want 503 then 201", first, second)
	}
	if out := e.b("intercept", "list"); !strings.Contains(out, "No intercept rules") {
		t.Errorf("a spent rule should be gone from the list:\n%s", out)
	}
}

// --skip 1 --times 1 fails the second request only, and `list` shows both
// counts as they run down.
func TestBrowserInterceptSkip_Chrome(t *testing.T) {
	e := newIcptE2E(t)
	e.b("intercept", "add", "AddTodo", "--status", "503", "--skip", "1", "--times", "1")
	if out := e.b("intercept", "list"); !strings.Contains(out, "skip 1 (1 left), times 1 (1 left)") {
		t.Errorf("list before:\n%s", out)
	}
	first := e.call("POST", "/api/todos")
	if out := e.b("intercept", "list"); !strings.Contains(out, "skip 1 (0 left), times 1 (1 left)") || !strings.Contains(out, "hits 0") {
		t.Errorf("list after the skipped request:\n%s", out)
	}
	second, third := e.call("POST", "/api/todos"), e.call("POST", "/api/todos")
	if first.Status != 201 || second.Status != 503 || third.Status != 201 {
		t.Errorf("--skip 1 --times 1: page saw %d, %d, %d; want 201, 503, 201", first.Status, second.Status, third.Status)
	}
	if out := e.b("intercept", "list"); !strings.Contains(out, "No intercept rules") {
		t.Errorf("a spent rule should be gone from the list:\n%s", out)
	}
	if out, err := e.run("browser", "intercept", "add", "AddTodo", "--status", "500", "--skip", "-1", "--sightmap-dir", e.dir); err == nil || !strings.Contains(out, "--skip must be 0 or more") {
		t.Errorf("--skip -1: err=%v\n%s", err, out)
	}
}

func TestBrowserInterceptStubBodyAndURLForm_Chrome(t *testing.T) {
	e := newIcptE2E(t)
	e.b("intercept", "add", "ListTodos", "--body", `[{"id":9}]`)
	if r := e.call("GET", "/api/todos"); r.Status != 200 || r.Body != `[{"id":9}]` {
		t.Errorf("--body: page saw %+v", r)
	}
	bodyFile := filepath.Join(filepath.Dir(e.dir), "stub.json")
	os.WriteFile(bodyFile, []byte(`{"from":"file"}`), 0o644)
	e.b("intercept", "add", "--url", "/api/**", "--method", "POST", "--status", "418", "--body-file", bodyFile)
	if r := e.call("POST", "/api/todos"); r.Status != 418 || r.Body != `{"from":"file"}` {
		t.Errorf("--url with --body-file: page saw %+v", r)
	}
	e.b("intercept", "add", "AddTodo", "--abort")
	if r := e.call("POST", "/api/todos"); r.Error == "" {
		t.Errorf("--abort: page saw %+v, want a network error", r)
	}

	// Mistakes are named, and nothing is half-added.
	for _, c := range []struct {
		want string
		args []string
	}{
		{"no request named \"Nope\"", []string{"intercept", "add", "Nope", "--status", "500"}},
		{"nothing to do", []string{"intercept", "add", "AddTodo"}},
		{"--abort", []string{"intercept", "add", "AddTodo", "--abort", "--status", "500"}},
	} {
		out, err := e.run(append(append([]string{"browser"}, c.args...), "--sightmap-dir", e.dir)...)
		if err == nil || !strings.Contains(out, c.want) {
			t.Errorf("%v: err=%v, want %q in\n%s", c.args, err, c.want, out)
		}
	}
	if out := e.b("intercept", "list", "--json"); strings.Count(out, `"id"`) != 3 {
		t.Errorf("a refused add must leave no rule; list:\n%s", out)
	}
}

// The verbs are `browser run` steps too, with the id kept for a later step.
func TestBrowserInterceptAsRunSteps_Chrome(t *testing.T) {
	e := newIcptE2E(t)
	script := fmt.Sprintf(`# a fault, a check, and putting things back
intercept add AddTodo --status 500
intercept list
eval 'call("POST", "/api/todos").then(r => { if (r.status !== 500) throw new Error("saw " + r.status); return r.status })'
intercept clear
eval 'call("POST", "/api/todos").then(r => { if (r.status !== 201) throw new Error("saw " + r.status); return r.status })'
`)
	out, errOut, err := e.runSplit(script, "browser", "run", "-", "--sightmap-dir", e.dir)
	if err != nil {
		t.Fatalf("run: %v\n%s%s", err, out, errOut)
	}
	if !strings.Contains(errOut, "all 5 steps passed") {
		t.Errorf("run output:\n%s%s", out, errOut)
	}
	// A step that fails to add stops the script and says which.
	_, errOut, err = e.runSplit("intercept add Nope --status 500\neval 1\n", "browser", "run", "-", "--sightmap-dir", e.dir)
	if err == nil || !strings.Contains(err.Error()+errOut, "no request named") {
		t.Errorf("a bad intercept step: err=%v\n%s", err, errOut)
	}
}
