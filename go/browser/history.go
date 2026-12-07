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

// HistoryGo moves the tab delta entries through its session history (-1 is
// Back, +1 is Forward) and waits until it has arrived: the page's URL is the
// entry's and its document is complete. It returns that URL.
//
// It goes through the history rather than calling history.back(), so it works
// the same for a full-page entry, a same-document one (pushState, a hash) and
// a page restored from the back/forward cache, only the first of which fires a
// load event. Arrival is therefore read off the page, not off an event.
func HistoryGo(ctx context.Context, conn *CDPConn, delta int) (string, error) {
	raw, err := conn.call(ctx, "Page.getNavigationHistory", nil)
	if err != nil {
		return "", fmt.Errorf("history: %w", err)
	}
	var h struct {
		CurrentIndex int `json:"currentIndex"`
		Entries      []struct {
			ID  int    `json:"id"`
			URL string `json:"url"`
		} `json:"entries"`
	}
	if err := json.Unmarshal(raw, &h); err != nil {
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
	for {
		select {
		case <-ctx.Done():
			return "", fmt.Errorf("history: still not at %s: %w", want.URL, ctx.Err())
		case <-time.After(50 * time.Millisecond):
		}
		raw, err := EvalJSON(ctx, conn, `[location.href, document.readyState]`)
		if err != nil {
			continue // the document is being replaced
		}
		var st [2]string
		if json.Unmarshal(raw, &st) == nil && st[0] == want.URL && st[1] == "complete" {
			return st[0], nil
		}
	}
}
