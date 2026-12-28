package browser

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"time"
)

// WatchState is what the in-page change observer reports: its counter and its
// identity.
type WatchState struct {
	// N counts the changes the observer has seen in this document.
	N int64 `json:"n"`
	// ID names the observer, chosen at random when it was installed. A
	// different ID than the last read means a different document, including one
	// the page restored from the back/forward cache (which keeps its observer,
	// so "was it just installed" cannot tell it from the page shown before).
	ID string `json:"id"`
}

// watchScript is watch.js: it installs window.__smWatch once per document and
// returns its counter and identity. See the file for what the counter counts.
//
//go:embed watch.js
var watchScript string

// WatchInstall installs the change observer when the document does not have
// it, and reports its counter and identity. Call it before a read and again
// after: equal counters and equal IDs mean nothing moved in between.
func WatchInstall(ctx context.Context, conn *CDPConn) (WatchState, error) {
	raw, err := EvalJSON(ctx, conn, watchScript)
	if err != nil {
		return WatchState{}, fmt.Errorf("watch: %w", err)
	}
	var st WatchState
	if err := json.Unmarshal(raw, &st); err != nil {
		return WatchState{}, fmt.Errorf("watch: %w", err)
	}
	return st, nil
}

// WatchWait waits until the page has changed since the counter was since and
// has been quiet for quiet (but not through more than maxChurn of continuous
// churn), or until heartbeat has passed with no change. It returns the counter
// and whether a change was seen. The observer must be installed.
func WatchWait(ctx context.Context, conn *CDPConn, since int64, heartbeat, quiet, maxChurn time.Duration) (int64, bool, error) {
	ctx, cancel := context.WithTimeout(ctx, heartbeat+maxChurn+5*time.Second)
	defer cancel()
	raw, err := EvalJSON(ctx, conn, fmt.Sprintf(`window.__smWatch ? window.__smWatch.wait(%d, %d, %d, %d) : { n: -1, changed: true }`,
		since, heartbeat.Milliseconds(), quiet.Milliseconds(), maxChurn.Milliseconds()))
	if err != nil {
		return 0, false, fmt.Errorf("watch: %w", err)
	}
	var r struct {
		N       int64 `json:"n"`
		Changed bool  `json:"changed"`
	}
	if err := json.Unmarshal(raw, &r); err != nil {
		return 0, false, fmt.Errorf("watch: %w", err)
	}
	return r.N, r.Changed, nil
}
