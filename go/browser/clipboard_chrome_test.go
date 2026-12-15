package browser

import (
	"net"
	"net/http"
	"strings"
	"testing"
	"time"
)

// Opt-in: SIGHTMAP_CHROME_E2E=1. A page's copy handler writes the clipboard on a
// user click; ReadClipboard reads it back from a tab nobody has focused.
func TestReadClipboard_Chrome(t *testing.T) {
	ctx, conn := fullPageChrome(t)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte(`<!doctype html><body><button id="b" style="position:absolute;left:10px;top:10px;width:120px;height:40px"
 onclick="navigator.clipboard.writeText('https://app.test/issue/WEB-1')">Copy link</button></body>`))
	})
	srv := &http.Server{Handler: mux}
	go srv.Serve(ln)
	t.Cleanup(func() { srv.Close() })

	if err := NavigateAndWaitIdle(ctx, conn, "http://"+ln.Addr().String()+"/", 5*time.Second); err != nil {
		t.Fatal(err)
	}
	if err := ClickAt(ctx, conn, 40, 30); err != nil {
		t.Fatal(err)
	}
	var got string
	for i := 0; i < 20; i++ {
		if got, err = ReadClipboard(ctx, conn); err == nil && got != "" {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if err != nil || got != "https://app.test/issue/WEB-1" {
		t.Fatalf("ReadClipboard = %q, %v", got, err)
	}
	if err := NavigateAndWaitIdle(ctx, conn, "data:text/html,x", 5*time.Second); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadClipboard(ctx, conn); err == nil || !strings.Contains(err.Error(), "no origin") {
		t.Errorf("a data: page: %v", err)
	}
}
