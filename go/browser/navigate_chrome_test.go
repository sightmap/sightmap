package browser

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// TestNavigateAndWaitLoad_Chrome checks the bounded load wait: a page that loads
// reports loaded; a parsed page whose image never arrives (its load event never
// fires) comes back usable within the bound, not loaded; and a page whose server
// never answers is an error within the bound instead of a hang.
//
// Opt-in: SIGHTMAP_CHROME_E2E=1 (uses FindChrome, or SIGHTMAP_CHROME).
func TestNavigateAndWaitLoad_Chrome(t *testing.T) {
	ctx, conn := fullPageChrome(t)
	hang := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/never.jpg", "/never":
			select {
			case <-hang:
			case <-r.Context().Done():
			}
			return
		case "/stuck-image":
			w.Header().Set("Content-Type", "text/html")
			fmt.Fprint(w, `<!doctype html><html><body>shop<img src="/never.jpg"></body></html>`)
		default:
			w.Header().Set("Content-Type", "text/html")
			fmt.Fprint(w, `<!doctype html><html><body>ok</body></html>`)
		}
	}))
	t.Cleanup(func() { close(hang); srv.Close() })

	loaded, err := NavigateAndWaitLoad(ctx, conn, srv.URL+"/", 5*time.Second)
	if err != nil || !loaded {
		t.Fatalf("plain page: loaded=%v err=%v, want loaded", loaded, err)
	}

	start := time.Now()
	loaded, err = NavigateAndWaitLoad(ctx, conn, srv.URL+"/stuck-image", time.Second)
	if err != nil || loaded {
		t.Fatalf("stuck image: loaded=%v err=%v, want usable and not loaded", loaded, err)
	}
	if d := time.Since(start); d > 4*time.Second {
		t.Errorf("stuck image took %v, want about the 1s bound", d)
	}
	if raw, err := EvalJSON(ctx, conn, `document.body.textContent`); err != nil || !strings.Contains(string(raw), "shop") {
		t.Errorf("stuck image: page text %s (%v), want the parsed page", raw, err)
	}

	start = time.Now()
	_, err = NavigateAndWaitLoad(ctx, conn, srv.URL+"/never", time.Second)
	if err == nil {
		t.Fatal("silent server: no error, want one")
	}
	if d := time.Since(start); d > 4*time.Second {
		t.Errorf("silent server took %v, want about the 1s bound", d)
	}
	t.Logf("silent server: %v", err)
}
