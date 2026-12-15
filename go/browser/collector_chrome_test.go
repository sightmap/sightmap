package browser

import (
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"
)

// consoleTexts is the text of every console entry the collector holds.
func consoleTexts(c *Collector) []string {
	entries, _ := c.Console(ConsoleFilter{})
	out := make([]string, len(entries))
	for i, e := range entries {
		out[i] = e.Text
	}
	return out
}

// count is how many of texts equal text.
func count(texts []string, text string) int {
	n := 0
	for _, t := range texts {
		if t == text {
			n++
		}
	}
	return n
}

// TestCollector_RecordsThroughNavigationAndReattach_Chrome checks against a real
// Chrome that the collector keeps recording a tab's console and network
//
//  1. through a cross-site navigation, where Chrome swaps the renderer and the
//     target id survives, and
//  2. after its own connection to the tab is closed, as a machine sleep or a
//     Chrome-side close does: the tab must be reattached by the collector's poll.
//
// Opt-in: SIGHTMAP_CHROME_E2E=1 (uses FindChrome, or SIGHTMAP_CHROME).
func TestCollector_RecordsThroughNavigationAndReattach_Chrome(t *testing.T) {
	ctx, addr := chromeBrowser(t)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, "<!doctype html><title>t</title>hello")
	}))
	t.Cleanup(srv.Close)
	_, port, _ := net.SplitHostPort(srv.Listener.Addr().String())
	// Different hostnames are different sites, so moving between them swaps the
	// renderer process.
	siteA, siteB := "http://127.0.0.1:"+port+"/", "http://localhost:"+port+"/"

	c := NewCollector(addr)
	c.Start()
	t.Cleanup(c.Stop)

	// attached returns the collector's connection to the one tab, or nil.
	attached := func() (string, *CDPConn) {
		c.tabsMu.Lock()
		defer c.tabsMu.Unlock()
		for id, tc := range c.tabs {
			return id, tc.conn
		}
		return "", nil
	}
	until := func(why string, ok func() bool) {
		t.Helper()
		deadline := time.Now().Add(15 * time.Second)
		for !ok() {
			if time.Now().After(deadline) {
				t.Fatalf("%s (console so far: %q)", why, consoleTexts(c))
			}
			time.Sleep(50 * time.Millisecond)
		}
	}
	var tab string
	var first *CDPConn
	until("collector never attached the tab", func() bool { tab, first = attached(); return first != nil })

	driver, err := ConnectTab(ctx, addr, tab)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { driver.Close() })
	logAndExpect := func(text, why string) {
		t.Helper()
		if _, err := EvalJSON(ctx, driver, fmt.Sprintf("console.log(%q)", text)); err != nil {
			t.Fatal(err)
		}
		until(why+": console "+text+" never recorded", func() bool { return slices.Contains(consoleTexts(c), text) })
	}

	if err := NavigateAndWait(ctx, driver, siteA); err != nil {
		t.Fatal(err)
	}
	logAndExpect("on-a", "same-site page")
	if err := NavigateAndWait(ctx, driver, siteB); err != nil {
		t.Fatal(err)
	}
	logAndExpect("on-b", "after a cross-site navigation")
	if id, conn := attached(); id != tab || conn != first {
		t.Fatalf("a cross-site navigation changed the attachment (tab %q→%q, same conn %v); it should not", tab, id, conn == first)
	}

	// The collector's connection ends; the tab is still open.
	first.Close()
	until("tab was not reattached on a new connection", func() bool { _, conn := attached(); return conn != nil && conn != first })
	// Same document, so Chrome still holds its console messages and Runtime.enable
	// on the new connection replays them. Entries recorded before the drop must
	// not be recorded again. The replay and this message share one event channel,
	// so once the message is recorded the replay has been processed.
	logAndExpect("after-reattach", "after the connection was closed")
	for _, text := range []string{"on-b", "after-reattach"} {
		if n := count(consoleTexts(c), text); n != 1 {
			t.Errorf("console %q recorded %d times after the reattach, want once (all: %q)", text, n, consoleTexts(c))
		}
	}
	if err := NavigateAndWait(ctx, driver, siteA); err != nil {
		t.Fatal(err)
	}
	until("network of the page loaded after reattach not recorded", func() bool {
		reqs, _ := c.Network(NetworkFilter{ResourceType: "document", URLSubstr: "127.0.0.1:" + port})
		return len(reqs) >= 2 // siteA before the close and again after
	})
}
