package main

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"
)

// A tracker with an input that saves on change (one PATCH per edit, none when
// the value did not change), a button that posts, and a link to a second page.
const requestFixture = `<!doctype html><title>t</title><body>
<input data-component="TitleField" id="title" value="first">
<button data-component="Archive" id="archive">Archive</button>
<a data-component="NextLink" href="/second">next</a>
<script>
let saved = document.getElementById('title').value;
document.getElementById('title').addEventListener('change', e => {
  if (e.target.value === saved) return;
  saved = e.target.value;
  fetch('/api/issues/WEB-1', {method: 'PATCH', headers: {'Content-Type': 'application/json'},
    body: JSON.stringify({title: saved, meta: {source: 'inline'}})});
});
document.getElementById('archive').addEventListener('click', () => fetch('/api/issues/WEB-1/archive', {method: 'POST'}));
</script></body>`

func requestSite() (http.Handler, *sync.Mutex, *[]string) {
	var mu sync.Mutex
	var seen []string
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			b, _ := io.ReadAll(r.Body)
			mu.Lock()
			seen = append(seen, r.Method+" "+r.URL.Path+" "+string(b))
			mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{}`)
			return
		}
		if r.URL.Path == "/__probe" {
			w.WriteHeader(204)
			return
		}
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, requestFixture)
	}), &mu, &seen
}

func TestExpectRequestRealPage(t *testing.T) {
	site, _, _ := requestSite()
	s := newE2ESession(t, site, corpusOf("TitleField", "Archive", "NextLink"))
	s.withDaemon()
	s.navigate("/")

	expect := func(timeoutMs string, args ...string) error {
		t.Helper()
		_, _, err := s.run(runExpect, append(args, "--timeout-ms", timeoutMs)...)
		return err
	}
	edit := func(v string) {
		t.Helper()
		if _, _, err := s.run(runFill, "TitleField", v); err != nil {
			t.Fatal(err)
		}
		if _, _, err := s.run(runKeyPress, "Tab"); err != nil { // blur: the change event
			t.Fatal(err)
		}
	}

	// Nothing has been written yet.
	if err := expect("300", "--request", "PATCH /api/issues/*", "--count", "0"); err != nil {
		t.Errorf("no PATCH yet: %v", err)
	}
	// One edit, exactly one write, and it carries the new value.
	edit("second")
	if err := expect("3000", "--request", "PATCH /api/issues/*", "--count", "1", "--body-has", "title=second", "--body-has", "meta.source=inline"); err != nil {
		t.Errorf("one write for one edit: %v", err)
	}
	// "No request when the value did not change": the same value again.
	before := time.Now()
	edit("second")
	if err := expect("1000", "--request", "PATCH /api/issues/*", "--count", "1", "--for", "600"); err != nil {
		t.Errorf("unchanged value sent another write (after %v): %v", time.Since(before), err)
	}
	// A failure says what it wanted and what the page sent.
	err := expect("400", "--request", "PATCH /api/issues/*", "--body-has", "title=nope")
	if err == nil {
		t.Fatal("a request with a different body satisfied the check")
	}
	for _, want := range []string{"want a request PATCH /api/issues/* with title=nope since navigate", "1 by method and URL, 0 with that body", "PATCH /api/issues/WEB-1"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("failure %q lacks %q", err, want)
		}
	}
	// Methods are told apart, and a click's request is waited for.
	if err := expect("400", "--request", "POST /api/*", "--count", "0"); err != nil {
		t.Errorf("no POST yet: %v", err)
	}
	if _, _, err := s.run(runClick, "Archive"); err != nil {
		t.Fatal(err)
	}
	if err := expect("3000", "--request", "POST /api/issues/*/archive", "--count", "1"); err != nil {
		t.Errorf("POST after click: %v", err)
	}

	// Window: the page load is the default boundary, so a reload forgets the
	// earlier writes without the buffer being cleared.
	s.navigate("/")
	if err := expect("500", "--request", "PATCH /api/issues/*", "--count", "0"); err != nil {
		t.Errorf("a reload kept the previous page's write in the window: %v", err)
	}
	// ...and the filtered read agrees, with the buffer still holding it all.
	out, _, err := s.run(runNetworkListForTab, "--method", "PATCH", "--path", "/api/issues/*", "--tab", s.tab)
	if err != nil || !strings.Contains(out, "PATCH http://") {
		t.Errorf("network list --method --path = %q, %v; want the earlier PATCH", out, err)
	}
	out, _, err = s.run(runNetworkListForTab, "--method", "PATCH", "--since", "navigate", "--tab", s.tab)
	if err != nil || strings.Contains(out, "PATCH http://") {
		t.Errorf("network list --since navigate = %q, %v; want no PATCH", out, err)
	}
	out, _, _ = s.run(runNetworkListForTab, "--method", "POST", "--path", "/api/*/archive", "--tab", s.tab)
	if !strings.Contains(out, "POST http://") || strings.Contains(out, "PATCH") {
		t.Errorf("network list --method POST --path = %q", out)
	}
}

// runNetworkListForTab is `network list` taking the session flags the e2e
// harness appends (--addr, which it does not use).
func runNetworkListForTab(args []string) error {
	var rest []string
	for i := 0; i < len(args); i++ {
		if args[i] == "--addr" {
			i++
			continue
		}
		rest = append(rest, args[i])
	}
	return runNetworkList(rest)
}

func TestExpectRequestSinceStepInRun(t *testing.T) {
	site, _, _ := requestSite()
	s := newE2ESession(t, site, corpusOf("TitleField", "Archive", "NextLink"))
	s.withDaemon()
	s.navigate("/")
	script := `
fill TitleField 'alpha'
keypress Tab
expect --request 'PATCH /api/issues/*' --body-has title=alpha --count 1 --since step
click Archive
expect --request 'POST /api/issues/*' --count 1 --since step
# the click began a new window: the earlier PATCH is not in it
expect --request 'PATCH /api/issues/*' --count 0 --since step
`
	f := t.TempDir() + "/journey.steps"
	if err := writeFile(f, script); err != nil {
		t.Fatal(err)
	}
	if _, stderr, err := s.run(runRun, f); err != nil {
		t.Fatalf("run: %v\n%s", err, stderr)
	}
	// --since step has no meaning outside a run script, and says so.
	if _, _, err := s.run(runExpect, "--request", "PATCH /x", "--since", "step"); err == nil || !strings.Contains(err.Error(), "needs a `run` script") {
		t.Errorf("--since step outside run: %v", err)
	}
}

// A page that loads an image, posts a body with a null in it, and links to a
// download (a navigation that never commits).
const requestWindowFixture = `<!doctype html><title>t</title><body>
<img id="logo" src="/logo.png">
<button data-component="Assign" id="assign">Assign</button>
<a data-component="Report" id="report" href="/report.csv">report</a>
<script>
document.getElementById('assign').addEventListener('click', () => fetch('/api/issues/WEB-1', {method: 'PATCH', headers: {'Content-Type': 'application/json'}, body: JSON.stringify({assignee: null, status: 'open'})}));
</script></body>`

func TestExpectRequestStaticNullAndDownload(t *testing.T) {
	site := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, "/api/"):
			io.Copy(io.Discard, r.Body)
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{}`)
		case r.URL.Path == "/logo.png":
			w.Header().Set("Content-Type", "image/png")
			// A 1x1 PNG.
			w.Write([]byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\x00\x01\x00\x00\x00\x01\x08\x06\x00\x00\x00\x1f\x15\xc4\x89\x00\x00\x00\rIDATx\x9cc\xfc\xcf\xc0\xf0\x1f\x00\x05\x00\x01\xff\x89\x99=\x1d\x00\x00\x00\x00IEND\xaeB`\x82"))
		case r.URL.Path == "/report.csv":
			w.Header().Set("Content-Type", "text/csv")
			w.Header().Set("Content-Disposition", `attachment; filename="report.csv"`)
			fmt.Fprint(w, "a,b\n1,2\n")
		case r.URL.Path == "/__probe":
			w.WriteHeader(204)
		default:
			w.Header().Set("Content-Type", "text/html")
			fmt.Fprint(w, requestWindowFixture)
		}
	})
	s := newE2ESession(t, site, corpusOf("Assign", "Report"))
	s.withDaemon()
	s.navigate("/")
	expect := func(timeoutMs string, args ...string) error {
		t.Helper()
		_, _, err := s.run(runExpect, append(args, "--timeout-ms", timeoutMs)...)
		return err
	}

	// A successful image is a request the page sent: the read includes static ones.
	if err := expect("3000", "--request", "GET /logo.png", "--count", "1"); err != nil {
		t.Errorf("the image the page loaded was not seen: %v", err)
	}
	if err := expect("300", "--request", "GET /logo.png", "--count", "0"); err == nil {
		t.Error("--count 0 passed for an image the page loaded")
	}

	// A key whose value is JSON null is present.
	if _, _, err := s.run(runClick, "Assign"); err != nil {
		t.Fatal(err)
	}
	if err := expect("3000", "--request", "PATCH /api/issues/*", "--body-has", "assignee", "--count", "1"); err != nil {
		t.Errorf("--body-has assignee (null) not present: %v", err)
	}
	if err := expect("3000", "--request", "PATCH /api/issues/*", "--body-has", "status=open", "--body-has", "assignee", "--count", "1"); err != nil {
		t.Errorf("null key beside a value: %v", err)
	}
	if err := expect("300", "--request", "PATCH /api/issues/*", "--body-has", "nope"); err == nil {
		t.Error("a missing key was present")
	}

	// A navigation that never commits (a download) leaves the page's window alone.
	if _, _, err := s.run(runClick, "Report"); err != nil {
		t.Fatal(err)
	}
	// The navigation request was sent (the collector has it), and never committed.
	deadline := time.Now().Add(5 * time.Second)
	for {
		out, _, _ := s.run(runNetworkListForTab, "--path", "/report.csv", "--tab", s.tab)
		if strings.Contains(out, "GET http://") {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("the download's Document request was never seen: %q", out)
		}
		time.Sleep(100 * time.Millisecond)
	}
	if err := expect("500", "--request", "PATCH /api/issues/*", "--count", "1"); err != nil {
		t.Errorf("a download moved the page-load window and lost the page's own write: %v", err)
	}
	// A real navigation does start a new window.
	s.navigate("/")
	if err := expect("500", "--request", "PATCH /api/issues/*", "--count", "0"); err != nil {
		t.Errorf("a committed navigation kept the previous page's write in the window: %v", err)
	}
}
