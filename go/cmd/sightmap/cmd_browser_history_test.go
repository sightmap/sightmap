package main

import (
	"fmt"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const historyFixture = `<!doctype html><title>page</title><body>
<h1 data-component="Where" id="where"></h1>
<button data-component="Push" onclick="history.pushState({}, '', '/pushed'); render()">push</button>
<button data-component="Replace" onclick="history.replaceState({}, '', '/replaced'); render()">replace</button>
<script>
function render() { document.getElementById('where').textContent = location.pathname }
addEventListener('popstate', render); render();
</script></body>`

func historySite() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, historyFixture)
	})
}

func TestBackForwardRealPage(t *testing.T) {
	s := newE2ESession(t, historySite(), corpusOf("Where", "Push", "Replace"))
	pathIs := func(want string) {
		t.Helper()
		if _, _, err := s.run(runExpect, "--url", want, "--timeout-ms", "1"); err != nil {
			t.Errorf("want url %s: %v", want, err)
		}
	}
	// Entries: /, /a (a full page load), /pushed (same document).
	s.navigate("/a")
	if _, _, err := s.run(runClick, "Push"); err != nil {
		t.Fatal(err)
	}
	pathIs("/pushed")

	// Back from a pushState entry is same-document: the page's own state follows.
	if _, stderr, err := s.run(runBack); err != nil || !strings.Contains(stderr, "went back to") {
		t.Fatalf("back: %v %q", err, stderr)
	}
	pathIs("/a")
	if _, _, err := s.run(runExpect, "Where[text*=/a]", "--timeout-ms", "2000"); err != nil {
		t.Errorf("the page did not re-render after back: %v", err)
	}
	// Back again crosses a document boundary and must wait for the new document.
	if _, _, err := s.run(runBack, "--settle"); err != nil {
		t.Fatal(err)
	}
	pathIs("/")
	if _, _, err := s.run(runForward); err != nil {
		t.Fatal(err)
	}
	pathIs("/a")
	if _, _, err := s.run(runForward); err != nil {
		t.Fatal(err)
	}
	pathIs("/pushed")
	// No entry ahead: say so, do not hang.
	_, _, err := s.run(runForward)
	if err == nil || !strings.Contains(err.Error(), "nothing to go forward to") {
		t.Errorf("forward at the end = %v", err)
	}

	// URL-replace versus push, the check this exists for: after a replace, Back
	// skips the replaced entry and goes to where the user came from.
	s.navigate("/b")
	if _, _, err := s.run(runClick, "Replace"); err != nil {
		t.Fatal(err)
	}
	pathIs("/replaced")
	if _, _, err := s.run(runBack); err != nil {
		t.Fatal(err)
	}
	pathIs("/pushed") // the entry before /b, not "/b" itself
}

func TestBackForwardSequence(t *testing.T) {
	s := newE2ESession(t, historySite(), corpusOf("Where", "Push", "Replace"))
	s.navigate("/a")
	s.navigate("/b")
	for _, step := range []struct {
		fn   func([]string) error
		args []string
	}{
		{runBack, []string{"--settle"}},
		{runExpect, []string{"--url", "/a"}},
		{runForward, nil},
		{runExpect, []string{"--url", "/b"}},
		{runExpect, []string{"Where[text*=/b]"}},
	} {
		if _, stderr, err := s.run(step.fn, step.args...); err != nil {
			t.Fatalf("%v: %v\n%s", step.args, err, stderr)
		}
	}
}

// Two history entries at the same URL, the second pushed by the page itself:
// going Back lands on the first, and the command must not return while the page
// being left (already at that URL) is still the document.
const sameURLFixture = `<!doctype html><title>same</title><body>
<h1 data-component="Mark" id="mark"></h1>
<button data-component="PushSame" onclick="history.pushState({n: 2}, '', location.href); document.getElementById('mark').textContent = 'second'">push</button>
<script>
document.getElementById('mark').textContent = 'first';
addEventListener('popstate', e => { document.getElementById('mark').textContent = e.state ? 'second' : 'first' });
</script></body>`

func TestBackSameURLEntries(t *testing.T) {
	site := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, sameURLFixture)
	})
	s := newE2ESession(t, site, corpusOf("Mark", "PushSame"))
	if _, _, err := s.run(runExpect, "Mark[text*=first]", "--timeout-ms", "2000"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.run(runClick, "PushSame"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.run(runExpect, "Mark[text*=second]", "--timeout-ms", "2000"); err != nil {
		t.Fatal(err)
	}
	// Back to the entry at the same URL: the page's own popstate shows "first".
	if _, _, err := s.run(runBack); err != nil {
		t.Fatalf("back: %v", err)
	}
	if _, _, err := s.run(runExpect, "Mark[text*=first]", "--timeout-ms", "1"); err != nil {
		t.Errorf("back returned before the traversal had arrived: %v", err)
	}
	if _, _, err := s.run(runForward); err != nil {
		t.Fatalf("forward: %v", err)
	}
	if _, _, err := s.run(runExpect, "Mark[text*=second]", "--timeout-ms", "1"); err != nil {
		t.Errorf("forward returned before the traversal had arrived: %v", err)
	}
}

// An app that sends a restored page to /login (an auth guard) on arrival: Back
// succeeds and reports where the page actually is.
func TestBackRedirectOnArrival(t *testing.T) {
	var guard atomic.Bool
	site := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if guard.Load() && r.URL.Path == "/private" {
			http.Redirect(w, r, "/login", http.StatusFound)
			return
		}
		// no-store keeps the page out of the back/forward cache, so Back reloads it
		// from the server, which is when an auth guard answers.
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, historyFixture)
	})
	s := newE2ESession(t, site, corpusOf("Where", "Push", "Replace"))
	s.navigate("/private")
	s.navigate("/home")
	guard.Store(true) // the session has expired by the time the user goes Back
	_, stderr, err := s.run(runBack)
	if err != nil {
		t.Fatalf("back into a redirect: %v", err)
	}
	if !strings.Contains(stderr, "went back to http://") || !strings.Contains(stderr, "/login") {
		t.Errorf("back reported %q, want the page's actual URL (/login)", stderr)
	}
}

// A back that restores the page from the back/forward cache issues no Document
// request, yet it is a new page load for `--since navigate`: what the page sent
// while the user was on the other page is not part of the restored page's
// window. The boundary moves on the navigation's commit, not on a request.
func TestBackFromBFCacheResetsSinceNavigate(t *testing.T) {
	page := func(name string) string {
		return fmt.Sprintf(`<!doctype html><title>%s</title><body data-restored="no">
<script>
fetch('/api/%s', {method: 'POST'});
addEventListener('pageshow', e => { if (e.persisted) document.body.dataset.restored = 'yes' });
</script></body>`, name, name)
	}
	site := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, "/api/"):
			fmt.Fprint(w, `{}`)
		case r.URL.Path == "/__probe":
			w.WriteHeader(204)
		default:
			w.Header().Set("Content-Type", "text/html")
			fmt.Fprint(w, page(strings.Trim(r.URL.Path, "/")))
		}
	})
	s := newE2ESession(t, site, corpusOf("Nothing"))
	s.withDaemon()
	s.navigate("/a")
	s.navigate("/b")
	// sent says whether the page sent a POST to path since its last load, as the daemon's
	// window reads it (the write is on the wire a moment after the page loads: wait for it).
	sent := func(path string, settle time.Duration) bool {
		t.Helper()
		deadline := time.Now().Add(settle)
		for {
			out, _, err := s.run(runNetworkListForTab, "--method", "POST", "--path", path, "--since", "navigate", "--tab", s.tab)
			if err != nil {
				t.Fatalf("network list: %v", err)
			}
			if strings.Contains(out, "POST http://") {
				return true
			}
			if time.Now().After(deadline) {
				return false
			}
			time.Sleep(100 * time.Millisecond)
		}
	}
	if !sent("/api/b", 3*time.Second) {
		t.Fatal("page b's own request is not in its window")
	}
	if sent("/api/a", 300*time.Millisecond) {
		t.Fatal("page a's request leaked into page b's window")
	}

	if _, _, err := s.run(runBack); err != nil {
		t.Fatalf("back: %v", err)
	}
	if got := s.eval(`document.body.dataset.restored`); got != `"yes"` {
		t.Skipf("this Chrome did not restore the page from the back/forward cache (restored=%s), so there is nothing to check", got)
	}
	// Restored page a: its window starts at the restore. Page b's request belongs
	// to the page that was left behind...
	if sent("/api/b", 500*time.Millisecond) {
		t.Error("after a bfcache back, the page left behind still counts in the window")
	}
	// ...and nothing has been sent since the restore.
	if sent("/api/a", 500*time.Millisecond) {
		t.Error("after a bfcache back, a request from before the restore counts")
	}
}
