package browser

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"
)

// TestNavigateAndWaitLoad_Bound walks NavigateAndWaitLoad through each way the
// bounded wait can end, against a fake CDP server, so CI covers it without
// Chrome (navigate_chrome_test.go does the same against a real browser): the
// load event fires; it never fires but the document was parsed (usable, not
// loaded); it never fires and the document is still parsing (error); and the
// server never answers Page.navigate (error).
func TestNavigateAndWaitLoad_Bound(t *testing.T) {
	const bound = 200 * time.Millisecond
	cases := []struct {
		name       string
		fireLoad   bool   // the fake server sends Page.loadEventFired after navigate
		hang       bool   // Page.navigate is never answered
		readyState string // what document.readyState answers
		wantLoaded bool
		wantErr    string // substring of the error; empty means none
	}{
		{name: "load event fires", fireLoad: true, readyState: "complete", wantLoaded: true},
		{name: "parsed, load late", readyState: "interactive"},
		{name: "complete, load event missed", readyState: "complete"},
		{name: "still parsing", readyState: "loading", wantErr: "document loading"},
		{name: "server never answers", hang: true, readyState: "loading", wantErr: "no response within"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			release := make(chan struct{})
			respond := func(method string) json.RawMessage {
				switch method {
				case "Page.navigate":
					if tc.hang {
						<-release
					}
				case "Runtime.evaluate":
					return json.RawMessage(fmt.Sprintf(`{"result":{"type":"string","value":%q}}`, tc.readyState))
				}
				return json.RawMessage(`{}`)
			}
			var conn *CDPConn
			if tc.fireLoad {
				conn = newFakeCDP(t, func(method string, _ json.RawMessage) json.RawMessage { return respond(method) })
			} else {
				conn = newFakeCDPSessions(t, func(_, method string, _ json.RawMessage) json.RawMessage { return respond(method) })
			}
			// Registered after the fake server's cleanups, so it runs first and the
			// blocked handler returns before the server shuts down.
			t.Cleanup(func() { close(release) })

			start := time.Now()
			loaded, err := NavigateAndWaitLoad(context.Background(), conn, "http://example.test/", bound)
			if d := time.Since(start); d > 5*time.Second {
				t.Errorf("took %v, want about the %v bound", d, bound)
			}
			if loaded != tc.wantLoaded {
				t.Errorf("loaded = %v, want %v", loaded, tc.wantLoaded)
			}
			switch {
			case tc.wantErr == "" && err != nil:
				t.Errorf("err = %v, want none", err)
			case tc.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tc.wantErr)):
				t.Errorf("err = %v, want one containing %q", err, tc.wantErr)
			}
		})
	}
}
