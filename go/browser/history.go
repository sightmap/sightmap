package browser

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// ErrNoHistoryEntry is returned by HistoryGo when the session history has no
// entry that far back or forward.
var ErrNoHistoryEntry = errors.New("no such history entry")

// historyPoll is how often HistoryGo looks for the traversal to have arrived.
var historyPoll = 50 * time.Millisecond

// HistoryGo moves the tab delta entries through its session history (-1 is
// Back, +1 is Forward) and waits until it has arrived: the requested entry is
// the tab's current one and its document is complete. It returns the URL the
// page is at then, which is the entry's own unless the page redirected on
// arrival (an auth guard sending Back to /login).
//
// It goes through the history rather than calling history.back(), so it works
// the same for a full-page entry, a same-document one (pushState, a hash) and
// a page restored from the back/forward cache, only the first of which fires a
// load event. Arrival is therefore read off the browser, not off an event, and
// not off the URL: two entries can have the same URL (an app that pushes the
// page's own URL again), and the page being left is then already "at" the
// entry's URL while the traversal is still under way. The history's current
// index says when the traversal has committed at the requested entry; a
// redirect on arrival replaces that entry and keeps its place, so the index
// holds, and the URL read afterwards is where the page really is.
func HistoryGo(ctx context.Context, conn *CDPConn, delta int) (string, error) {
	h, err := navigationHistory(ctx, conn)
	if err != nil {
		return "", fmt.Errorf("history: %w", err)
	}
	i := h.CurrentIndex + delta
	if i < 0 || i >= len(h.Entries) {
		return "", ErrNoHistoryEntry
	}
	want := h.Entries[i]
	if _, err := conn.call(ctx, "Page.navigateToHistoryEntry", map[string]interface{}{"entryId": want.ID}); err != nil {
		return "", fmt.Errorf("history: %w", err)
	}
	var at string    // the last URL the page was seen at
	arrived := false // the traversal has committed at the requested entry
	for {
		select {
		case <-ctx.Done():
			return "", fmt.Errorf("history: waited for %s, the page was at %s: %w", want.URL, orUnknown(at), ctx.Err())
		case <-time.After(historyPoll):
		}
		if !arrived {
			cur, err := navigationHistory(ctx, conn)
			if err != nil {
				continue // the tab is mid-navigation
			}
			arrived = cur.CurrentIndex == i
		}
		raw, err := EvalJSON(ctx, conn, `[location.href, document.readyState]`)
		if err != nil {
			continue // the document is being replaced
		}
		var st [2]string
		if json.Unmarshal(raw, &st) != nil {
			continue
		}
		at = st[0]
		if arrived && st[1] == "complete" {
			return st[0], nil
		}
	}
}

func orUnknown(url string) string {
	if url == "" {
		return "(unknown: it never answered)"
	}
	return url
}

type navHistory struct {
	CurrentIndex int `json:"currentIndex"`
	Entries      []struct {
		ID  int    `json:"id"`
		URL string `json:"url"`
	} `json:"entries"`
}

func navigationHistory(ctx context.Context, conn *CDPConn) (navHistory, error) {
	var h navHistory
	raw, err := conn.call(ctx, "Page.getNavigationHistory", nil)
	if err != nil {
		return h, err
	}
	return h, json.Unmarshal(raw, &h)
}
