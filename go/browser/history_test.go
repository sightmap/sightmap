package browser

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeHistory is a tab's session history as CDP reports it, and the page's
// location: navigateToHistoryEntry starts a traversal that commits only after
// commitAfter further history reads, so a test can see HistoryGo wait for it.
type fakeHistory struct {
	mu          sync.Mutex
	urls        []string // the entries' URLs, entry i has id i+1
	current     int
	pageURL     string // what location.href says
	arrivedURL  string // what location.href says once the traversal commits ("" = the entry's own URL)
	commitAfter int    // history reads before a started traversal commits
	target      int    // the traversal in progress, -1 when none
	reads       int
	traversals  int
}

func (h *fakeHistory) conn(t *testing.T) *CDPConn {
	h.target = -1
	return newFakeCDP(t, func(method string, params json.RawMessage) json.RawMessage {
		h.mu.Lock()
		defer h.mu.Unlock()
		switch method {
		case "Page.getNavigationHistory":
			if h.target >= 0 {
				if h.reads >= h.commitAfter {
					h.current = h.target
					h.pageURL = h.urls[h.target]
					if h.arrivedURL != "" {
						h.pageURL = h.arrivedURL
					}
					h.target = -1
				}
				h.reads++
			}
			type entry struct {
				ID  int    `json:"id"`
				URL string `json:"url"`
			}
			var es []entry
			for i, u := range h.urls {
				es = append(es, entry{ID: i + 1, URL: u})
			}
			b, _ := json.Marshal(map[string]any{"currentIndex": h.current, "entries": es})
			return b
		case "Page.navigateToHistoryEntry":
			var p struct {
				EntryID int `json:"entryId"`
			}
			json.Unmarshal(params, &p)
			h.target, h.reads = p.EntryID-1, 0
			h.traversals++
		case "Runtime.evaluate":
			return json.RawMessage(fmt.Sprintf(`{"result":{"type":"object","value":[%q,"complete"]}}`, h.pageURL))
		}
		return json.RawMessage(`{}`)
	})
}

func fastHistory(t *testing.T) {
	t.Helper()
	old := historyPoll
	historyPoll = time.Millisecond
	t.Cleanup(func() { historyPoll = old })
}

// Two entries with the same URL: the page being left already reads as the
// entry's URL, so only the history's current index says the traversal arrived.
func TestHistoryGo_WaitsForTheEntryNotTheURL(t *testing.T) {
	fastHistory(t)
	h := &fakeHistory{urls: []string{"http://x/a", "http://x/a"}, current: 1, pageURL: "http://x/a", commitAfter: 5}
	conn := h.conn(t)
	at, err := HistoryGo(context.Background(), conn, -1)
	if err != nil || at != "http://x/a" {
		t.Fatalf("HistoryGo = %q, %v", at, err)
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.current != 0 || h.target != -1 {
		t.Errorf("returned before the traversal committed: current=%d target=%d reads=%d", h.current, h.target, h.reads)
	}
}

// An app that sends Back to /login on arrival: the traversal commits at the
// requested entry, the page reports the redirected URL, and that is what the
// command returns instead of waiting for the entry's own URL until it times out.
func TestHistoryGo_RedirectOnArrival(t *testing.T) {
	fastHistory(t)
	h := &fakeHistory{urls: []string{"http://x/private", "http://x/home"}, current: 1, pageURL: "http://x/home", commitAfter: 2, arrivedURL: "http://x/login"}
	conn := h.conn(t)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	at, err := HistoryGo(ctx, conn, -1)
	if err != nil || at != "http://x/login" {
		t.Fatalf("HistoryGo = %q, %v; want http://x/login, nil", at, err)
	}
}

// A traversal that never commits times out and says both what it waited for and
// where the page was.
func TestHistoryGo_TimeoutNamesWantAndActual(t *testing.T) {
	fastHistory(t)
	h := &fakeHistory{urls: []string{"http://x/a", "http://x/b"}, current: 1, pageURL: "http://x/b", commitAfter: 1 << 30}
	conn := h.conn(t)
	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()
	_, err := HistoryGo(ctx, conn, -1)
	if err == nil {
		t.Fatal("a traversal that never committed returned")
	}
	for _, want := range []string{"waited for http://x/a", "the page was at http://x/b"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q lacks %q", err, want)
		}
	}
}

func TestHistoryGo_NoEntryThatWay(t *testing.T) {
	fastHistory(t)
	h := &fakeHistory{urls: []string{"http://x/a"}, current: 0, pageURL: "http://x/a"}
	conn := h.conn(t)
	for _, d := range []int{-1, 1} {
		if _, err := HistoryGo(context.Background(), conn, d); err != ErrNoHistoryEntry {
			t.Errorf("delta %d: %v, want ErrNoHistoryEntry", d, err)
		}
	}
	if h.traversals != 0 {
		t.Errorf("traversed %d times with nowhere to go", h.traversals)
	}
}
