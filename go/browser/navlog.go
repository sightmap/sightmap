package browser

import (
	"context"
	"encoding/json"
	"slices"
	"sync"
	"time"
)

// The navigation log: each navigation of a tab's main frame, with how the page
// got there. The daemon keeps it beside the console and network logs. It sees
// every document a tab has, so unlike a watcher injected into the page it does
// not lose entries when the document is replaced.
//
// # What tells the kinds apart
//
// CDP reports a navigation as an event and says little about its kind.
// Page.frameNavigated means a new document committed (a load, a reload, a
// replacement, or a traversal to another document). Page.navigatedWithinDocument
// means the document stayed (pushState, replaceState, a fragment change, a
// traversal to a same-document entry), and its own navigationType is no help:
// Chrome reports a history.back() to a pushState entry as "fragment". Neither
// event says whether the navigation pushed, replaced or traversed.
//
// The session history does. Page.getNavigationHistory lists the tab's entries
// by id, and an id is never reused. After an event the log reads the history
// and compares it with the one it tracked:
//
//   - a new entry right after the page's own: pushed (loaded, for a new document);
//   - the page's entry again: replaced (reloaded, for a new document: a reload
//     keeps its entry);
//   - another entry the history already had: traversed;
//   - the page's entry gone and a new one in its place: replaced. Chrome makes
//     a navigation that replaces the entry (location.replace, the Navigation
//     API's history: "replace", a link to the current URL) a new entry, in the
//     same slot.
//
// It goes by entry ids and not positions because Chrome keeps at most 50
// entries and drops the oldest, which moves every position.
//
// The read comes after the event, so by then more navigations may have
// happened: two pushState calls in one task are two events and one read that
// shows both. Events are handled in batches with one history read per batch,
// and each event advances the tracked history by one navigation toward what
// was read (see step), so a pushState followed at once by a replaceState (a
// router redirecting on load) is still pushed, then replaced.
//
// # What CDP cannot tell
//
// A link click, a typed URL, a form submit and `browser navigate` all commit a
// new document in a new entry: they are all loaded. A fragment change and a
// pushState both add an entry in the same document: both pushed. A navigation
// to the page's own URL (a click on a link to it, `browser navigate` to it)
// replaces the entry, so it is replaced and not loaded. When the history cannot
// be read (the tab is closing or busy), a new document is loaded and a
// same-document navigation pushed, the best guess without it. Navigations that
// happen while the daemon has no connection to the tab (a machine's sleep) are
// not seen; on reconnecting, the page the tab is then on is logged as loaded if
// it is not the one last logged. A tab's first entry is the page it was on when
// the daemon attached to it (loaded), unless it was blank.

// DefaultMaxNavigations is the cap of the navigation log. Only a page that
// rewrites its URL over and over, or a reader that stays away for long, drops
// the oldest entries, which the query surface then reports.
const DefaultMaxNavigations = 1000

// NavigationKind is how a tab's main frame came to a page.
type NavigationKind string

const (
	// NavigationLoaded is a new document from a link, a typed URL, a form
	// submit or `browser navigate`.
	NavigationLoaded NavigationKind = "loaded"
	// NavigationReloaded is the same entry loaded again (location.reload(),
	// the browser's reload).
	NavigationReloaded NavigationKind = "reloaded"
	// NavigationPushed is a new history entry in the same document:
	// history.pushState, a fragment change, a Navigation API push.
	NavigationPushed NavigationKind = "pushed"
	// NavigationReplaced is a history entry that took the place of the current
	// one: history.replaceState, location.replace, navigation.navigate with
	// history: "replace", or a navigation to the page's own URL.
	NavigationReplaced NavigationKind = "replaced"
	// NavigationTraversed is a move to an entry already in the history: back,
	// forward, history.go, including a page restored from the back/forward
	// cache.
	NavigationTraversed NavigationKind = "traversed"
)

// Navigation is one entry of the navigation log.
type Navigation struct {
	// Seq numbers the entries of the session 1, 2, 3, ... across all tabs, so a
	// reader that keeps the last Seq it saw can ask for the entries after it.
	Seq  int            `json:"seq"`
	Tab  string         `json:"tab"`  // the tab's target id
	URL  string         `json:"url"`  // where the tab's main frame went, fragment included
	Kind NavigationKind `json:"kind"` // how it got there
	Ts   int64          `json:"ts"`   // when, in unix milliseconds
}

// NavigationFilter narrows a Navigations query.
type NavigationFilter struct {
	Tab string // exact tab match, or "" for all
	// Limit keeps N entries (0 = all): the most recent N, or, when After is
	// set, the first N after it, so a reader paging forward skips none.
	Limit int
	// After, when set, keeps only the entries with a Seq greater than it.
	After *int
	// SinceNavigation keeps only the entries since their tab last began a
	// document (the entry that began it included). SinceTs keeps entries at or
	// after this unix-millisecond time (0 = no bound).
	SinceNavigation bool
	SinceTs         int64
}

// NavigationDrops counts what the navigation ring has dropped from its front.
type NavigationDrops struct {
	Total int
	// InWindow is how many of them fell inside the query's own window (its tab,
	// after its cursor, since its time or page load). When it is not 0 the
	// reader lost entries.
	InWindow int
}

// Navigations returns the logged navigations matching f (oldest→newest) and
// what the ring has dropped.
func (c *Collector) Navigations(f NavigationFilter) ([]Navigation, NavigationDrops) {
	return c.navlog.read(f)
}

// navLog is the navigation log and what it tracks per tab to classify the
// next navigation. Its zero value is ready to use.
type navLog struct {
	mu        sync.Mutex
	max       int // ring cap; 0 is DefaultMaxNavigations
	entries   []Navigation
	last      int // Seq of the newest entry
	dropped   int
	evictions evictionLog
	// docSeq is, per tab, the Seq of the entry that began its current
	// document, for NavigationFilter.SinceNavigation.
	docSeq map[string]int
	// hist is, per tab, the session history as far as the log has followed it.
	// A tab with no entry has not been read yet.
	hist map[string]historyView
}

// historyView is a tab's session history as the log tracks it: the ids of its
// entries, oldest first, which one is current, and the URL the log last saw
// the current one at.
type historyView struct {
	ids []int
	cur int // index of the current entry in ids
	url string
}

func (v historyView) currentID() int { return v.ids[v.cur] }

// viewOf is the tracked form of a history read from Chrome; ok is false for a
// history with no current entry.
func viewOf(h navHistory) (historyView, bool) {
	if h.CurrentIndex < 0 || h.CurrentIndex >= len(h.Entries) {
		return historyView{}, false
	}
	ids := make([]int, len(h.Entries))
	for i, e := range h.Entries {
		ids[i] = e.ID
	}
	return historyView{ids: ids, cur: h.CurrentIndex, url: h.Entries[h.CurrentIndex].URL}, true
}

// navEvent is one committed navigation of a tab's main frame.
type navEvent struct {
	url      string
	crossDoc bool  // a new document (Page.frameNavigated), not the same one
	ts       int64 // unix milliseconds, when the event arrived
}

// step classifies one navigation. prev is the history as tracked up to the
// navigation before it and now a history read no earlier than this navigation,
// which may already show navigations after it. It returns the kind and prev
// advanced by this navigation alone: a new entry after the page's own is taken
// as this navigation's push, whatever follows it in now, and left for the
// navigation it belongs to.
func step(prev historyView, ev navEvent, now historyView) (NavigationKind, historyView) {
	newKind := NavigationPushed
	if ev.crossDoc {
		newKind = NavigationLoaded
	}
	curID := prev.currentID()
	if at := slices.Index(now.ids, curID); at >= 0 && at+1 < len(now.ids) && !slices.Contains(prev.ids, now.ids[at+1]) {
		return newKind, historyView{ids: slices.Clone(now.ids[:at+2]), cur: at + 1, url: ev.url}
	}
	next := now
	next.url = ev.url
	tid := now.currentID()
	switch {
	case tid == curID:
		switch {
		case !ev.crossDoc:
			return NavigationReplaced, next
		case isBlankURL(prev.url):
			return NavigationLoaded, next
		}
		return NavigationReloaded, next
	case slices.Contains(prev.ids, tid):
		next = prev
		next.cur = slices.Index(prev.ids, tid)
		next.url = ev.url
		return NavigationTraversed, next
	}
	// The page's entry is gone and another stands in its place. The first
	// document of a tab replaces its blank initial entry, which is a load.
	if ev.crossDoc && isBlankURL(prev.url) {
		return NavigationLoaded, next
	}
	return NavigationReplaced, next
}

// append adds an entry. Caller must hold l.mu.
func (l *navLog) append(tab string, kind NavigationKind, url string, ts int64, crossDoc bool) {
	l.last++
	l.entries = append(l.entries, Navigation{Seq: l.last, Tab: tab, URL: url, Kind: kind, Ts: ts})
	if crossDoc {
		if l.docSeq == nil {
			l.docSeq = map[string]int{}
		}
		l.docSeq[tab] = l.last
	}
	limit := l.max
	if limit == 0 {
		limit = DefaultMaxNavigations
	}
	if over := len(l.entries) - limit; over > 0 {
		for _, e := range l.entries[:over] {
			l.evictions.add(e.Tab, evicted{index: e.Seq, ts: e.Ts})
		}
		l.entries = l.entries[over:]
		l.dropped += over
	}
}

// baseline records the history a tab has when the log attaches to it; now is
// nil when it could not be read. The page the tab is on is logged as loaded,
// unless it is blank, or this is a reattach to a tab the log already followed
// and the page is the one last logged.
func (l *navLog) baseline(tab string, now *historyView, ts int64) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if now == nil {
		return
	}
	prev, known := l.hist[tab]
	l.setHist(tab, *now)
	if isBlankURL(now.url) || (known && prev.currentID() == now.currentID() && prev.url == now.url) {
		return
	}
	l.append(tab, NavigationLoaded, now.url, ts, true)
}

// observe logs a batch of navigations of a tab, oldest first, given the
// history read after the last of them (nil: it could not be read).
func (l *navLog) observe(tab string, events []navEvent, now *historyView) {
	l.mu.Lock()
	defer l.mu.Unlock()
	prev, known := l.hist[tab]
	for _, ev := range events {
		var kind NavigationKind
		if now != nil && known {
			kind, prev = step(prev, ev, *now)
		} else {
			// Nothing to compare with: the history could not be read, now or
			// earlier. A history that can be read is adopted for the next ones.
			kind = NavigationPushed
			if ev.crossDoc {
				kind = NavigationLoaded
			}
			known = now != nil
			if known {
				prev = *now
				prev.url = ev.url
			}
		}
		l.append(tab, kind, ev.url, ev.ts, ev.crossDoc)
	}
	if known {
		l.setHist(tab, prev)
	} else {
		delete(l.hist, tab)
	}
}

func (l *navLog) setHist(tab string, v historyView) {
	if l.hist == nil {
		l.hist = map[string]historyView{}
	}
	l.hist[tab] = v
}

// forget drops what the log tracks of a closed tab. Its entries stay in the ring.
func (l *navLog) forget(tab string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.hist, tab)
	delete(l.docSeq, tab)
	l.evictions.forget(tab)
}

func (l *navLog) read(f NavigationFilter) ([]Navigation, NavigationDrops) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]Navigation, 0, len(l.entries))
	for _, e := range l.entries {
		if (f.Tab != "" && e.Tab != f.Tab) ||
			(f.After != nil && e.Seq <= *f.After) ||
			e.Ts < f.SinceTs ||
			(f.SinceNavigation && e.Seq < l.docSeq[e.Tab]) {
			continue
		}
		out = append(out, e)
	}
	switch {
	case f.Limit <= 0 || len(out) <= f.Limit:
	case f.After != nil:
		out = out[:f.Limit]
	default:
		out = out[len(out)-f.Limit:]
	}
	return out, NavigationDrops{Total: l.dropped, InWindow: l.droppedInWindow(f)}
}

// droppedInWindow counts the dropped entries that f's window would have held.
// Caller must hold l.mu.
func (l *navLog) droppedInWindow(f NavigationFilter) int {
	n := 0
	count := func(tab string, marks []evicted) {
		for _, m := range marks {
			if m.ts < f.SinceTs ||
				(f.After != nil && m.index <= *f.After) ||
				(f.SinceNavigation && m.index < l.docSeq[tab]) {
				continue
			}
			n++
		}
	}
	if f.Tab != "" {
		count(f.Tab, l.evictions.byTab[f.Tab])
		return n
	}
	for tab, marks := range l.evictions.byTab {
		count(tab, marks)
	}
	return n
}

// navQueue holds a tab's navigation events from the connection's read loop to
// the goroutine that classifies them. The read loop must not wait on Chrome
// (a command's response arrives on the same loop), so the events are queued
// without bound: Chrome limits history API calls to a few hundred per ten
// seconds.
type navQueue struct {
	mu     sync.Mutex
	events []navEvent
	wake   chan struct{}
}

func newNavQueue() *navQueue { return &navQueue{wake: make(chan struct{}, 1)} }

func (q *navQueue) push(ev navEvent) {
	q.mu.Lock()
	q.events = append(q.events, ev)
	q.mu.Unlock()
	select {
	case q.wake <- struct{}{}:
	default:
	}
}

func (q *navQueue) take() []navEvent {
	q.mu.Lock()
	defer q.mu.Unlock()
	events := q.events
	q.events = nil
	return events
}

// parseNavCommit reads a Page.frameNavigated event: the main frame's new
// document. A page Chrome could not load commits an error page; its URL is the
// one the navigation was for.
func parseNavCommit(raw json.RawMessage) (navEvent, bool) {
	var ev struct {
		Frame struct {
			ParentID       string `json:"parentId"`
			URL            string `json:"url"`
			URLFragment    string `json:"urlFragment"`
			UnreachableURL string `json:"unreachableUrl"`
		} `json:"frame"`
	}
	if json.Unmarshal(raw, &ev) != nil || ev.Frame.ParentID != "" {
		return navEvent{}, false
	}
	url := ev.Frame.URL + ev.Frame.URLFragment
	if ev.Frame.UnreachableURL != "" {
		url = ev.Frame.UnreachableURL
	}
	return navEvent{url: url, crossDoc: true, ts: time.Now().UnixMilli()}, true
}

// parseNavWithinDocument reads a Page.navigatedWithinDocument event of the
// tab's main frame, whose frame id is the tab's target id.
func parseNavWithinDocument(raw json.RawMessage, tab string) (navEvent, bool) {
	var ev struct {
		FrameID string `json:"frameId"`
		URL     string `json:"url"`
	}
	if json.Unmarshal(raw, &ev) != nil || ev.FrameID != tab {
		return navEvent{}, false
	}
	return navEvent{url: ev.URL, ts: time.Now().UnixMilli()}, true
}

// navHistoryTimeout bounds the reads of one history, retries included, so a tab
// that never answers cannot hold up the log of its navigations.
const navHistoryTimeout = 5 * time.Second

// navHistoryRetry is how long to wait before reading a history again. Chrome
// refuses the read ("Not attached to an active page") for a moment while it
// swaps the page's renderer, which it does for a reload as for a cross-site
// navigation, right when the navigation is reported.
const navHistoryRetry = 25 * time.Millisecond

// readNavHistory reads a tab's session history; nil when it cannot be read.
func readNavHistory(ctx context.Context, conn *CDPConn) *historyView {
	ctx, cancel := context.WithTimeout(ctx, navHistoryTimeout)
	defer cancel()
	for {
		h, err := navigationHistory(ctx, conn)
		if err == nil {
			v, ok := viewOf(h)
			if !ok {
				return nil
			}
			return &v
		}
		if conn.isClosed() {
			return nil
		}
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(navHistoryRetry):
		}
	}
}

// watchNavigations starts logging the main-frame navigations of a tab until
// ctx ends. It reads the history the tab has now, which must happen before
// Page.enable: an event can then only be later than what was read. It runs on
// the attach goroutine.
func (c *Collector) watchNavigations(ctx context.Context, tabID string, conn *CDPConn) {
	q := newNavQueue()
	conn.OnEvent("Page.frameNavigated", func(raw json.RawMessage) {
		if ev, ok := parseNavCommit(raw); ok {
			q.push(ev)
		}
	})
	conn.OnEvent("Page.navigatedWithinDocument", func(raw json.RawMessage) {
		if ev, ok := parseNavWithinDocument(raw, tabID); ok {
			q.push(ev)
		}
	})
	c.navlog.baseline(tabID, readNavHistory(ctx, conn), time.Now().UnixMilli())
	c.wg.Add(1)
	go func() {
		defer c.wg.Done()
		for {
			select {
			case <-ctx.Done():
				return
			case <-q.wake:
			}
			events := q.take()
			if len(events) == 0 {
				continue
			}
			c.navlog.observe(tabID, events, readNavHistory(ctx, conn))
		}
	}()
}
