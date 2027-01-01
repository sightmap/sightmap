package browser

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
)

// chromeHistory is a tab's session history as Chrome keeps it: entries with ids
// that are never reused and the URLs they are at, a current entry, and a cap on
// the entries that drops the oldest. Each operation is one navigation; view is
// what getNavigationHistory would answer after it.
type chromeHistory struct {
	nextID int
	ids    []int
	urls   []string
	cur    int
	max    int
}

func newChromeHistory(url string) *chromeHistory {
	return &chromeHistory{nextID: 1, ids: []int{1}, urls: []string{url}, max: 50}
}

// push adds an entry after the current one, dropping the entries that followed it.
func (h *chromeHistory) push(url string) {
	h.nextID++
	h.ids = append(h.ids[:h.cur+1], h.nextID)
	h.urls = append(h.urls[:h.cur+1], url)
	h.cur++
	if over := len(h.ids) - h.max; over > 0 {
		h.ids, h.urls = h.ids[over:], h.urls[over:]
		h.cur -= over
	}
}

// replaceState changes the current entry's URL; the entry keeps its id.
func (h *chromeHistory) replaceState(url string) { h.urls[h.cur] = url }

// replaceEntry is a navigation that replaces the current entry with a new one
// in the same slot (location.replace, a link to the page's own URL).
func (h *chromeHistory) replaceEntry(url string) {
	h.nextID++
	h.ids[h.cur], h.urls[h.cur] = h.nextID, url
}

func (h *chromeHistory) goTo(i int) { h.cur = i }

func (h *chromeHistory) view() *historyView {
	return &historyView{ids: slices.Clone(h.ids), urls: slices.Clone(h.urls), cur: h.cur}
}

// kinds is the log's entries as "kind url", oldest first.
func kinds(l *navLog) []string {
	entries, _ := l.read(NavigationFilter{})
	out := make([]string, len(entries))
	for i, e := range entries {
		out[i] = string(e.Kind) + " " + e.URL
	}
	return out
}

func want(t *testing.T, l *navLog, wantEntries ...string) {
	t.Helper()
	if got := kinds(l); !slices.Equal(got, wantEntries) {
		t.Errorf("navigation log:\n got %q\nwant %q", got, wantEntries)
	}
}

// documents says, for each of the log's entries oldest first, whether it stayed
// in the tab's document ("s") or made a new one ("d").
func documents(l *navLog) string {
	entries, _ := l.read(NavigationFilter{})
	out := make([]byte, len(entries))
	for i, e := range entries {
		out[i] = 'd'
		if e.SameDocument {
			out[i] = 's'
		}
	}
	return string(out)
}

func wantDocuments(t *testing.T, l *navLog, want string) {
	t.Helper()
	if got := documents(l); got != want {
		t.Errorf("same document (s) or new (d) per entry:\n got %s\nwant %s", got, want)
	}
}

func doc(url string) navEvent  { return navEvent{url: url, crossDoc: true} }
func same(url string) navEvent { return navEvent{url: url} }

// One navigation per history read: each kind comes out of what the history did.
func TestNavLogClassifiesEachKind(t *testing.T) {
	var l navLog
	h := newChromeHistory("about:blank")
	l.baseline("t", h.view(), 1)

	do := func(op func(), ev navEvent) {
		t.Helper()
		op()
		l.observe("t", []navEvent{ev}, h.view())
	}
	do(func() { h.push("http://a/") }, doc("http://a/"))                        // typed URL, link, form, browser navigate
	do(func() { h.push("http://a/p1") }, same("http://a/p1"))                   // pushState, or a fragment change
	do(func() { h.replaceState("http://a/p2") }, same("http://a/p2"))           // replaceState
	do(func() { h.push("http://a/p2#h") }, same("http://a/p2#h"))               // location.hash =
	do(func() { h.goTo(h.cur - 1) }, same("http://a/p2"))                       // history.back() to a same-document entry
	do(func() { h.goTo(h.cur + 1) }, same("http://a/p2#h"))                     // history.forward()
	do(func() { h.goTo(1) }, doc("http://a/"))                                  // history.go(-3) to an entry of another document
	do(func() {}, doc("http://a/"))                                             // location.reload(): same entry, new document
	do(func() { h.replaceEntry("http://a/") }, doc("http://a/"))                // a link to the page's own URL
	do(func() { h.replaceEntry("http://a/other") }, doc("http://a/other"))      // location.replace()
	do(func() { h.push("http://a/other?tab=2") }, same("http://a/other?tab=2")) // pushState from the replaced entry

	want(t, &l,
		"loaded http://a/",
		"pushed http://a/p1",
		"replaced http://a/p2",
		"pushed http://a/p2#h",
		"traversed http://a/p2",
		"traversed http://a/p2#h",
		"traversed http://a/",
		"reloaded http://a/",
		"replaced http://a/",
		"replaced http://a/other",
		"pushed http://a/other?tab=2",
	)
	// Every one of them but a push or a replaceState, or a back or forward
	// within the document, is a new document: a replaced entry and a traversal
	// are either, by what the event was.
	wantDocuments(t, &l, "dsssssdddds")
}

// Several navigations can happen before the history is read: the log still says
// what each one was, in the order they happened.
func TestNavLogBursts(t *testing.T) {
	tests := []struct {
		name   string
		ops    func(h *chromeHistory)
		events []navEvent
		want   []string
		docs   string // per entry of want: s for the same document, d for a new one
	}{
		{
			name: "a router pushes twice and replaces in one task",
			ops: func(h *chromeHistory) {
				h.push("http://a/d1")
				h.push("http://a/d2")
				h.replaceState("http://a/d3")
			},
			events: []navEvent{same("http://a/d1"), same("http://a/d2"), same("http://a/d3")},
			want:   []string{"pushed http://a/d1", "pushed http://a/d2", "replaced http://a/d3"},
			docs:   "sss",
		},
		{
			name: "a page redirects with replaceState right after it loads",
			ops: func(h *chromeHistory) {
				h.push("http://a/login")
				h.replaceState("http://a/home")
			},
			events: []navEvent{doc("http://a/login"), same("http://a/home")},
			want:   []string{"loaded http://a/login", "replaced http://a/home"},
			docs:   "ds",
		},
		{
			name:   "a reload whose page then rewrites its URL",
			ops:    func(h *chromeHistory) { h.replaceState("http://a/?page=2") },
			events: []navEvent{doc("http://a/"), same("http://a/?page=2")},
			want:   []string{"reloaded http://a/", "replaced http://a/?page=2"},
			docs:   "ds",
		},
		{
			name: "a push, a back and a replaceState",
			ops: func(h *chromeHistory) {
				h.push("http://a/p")
				h.goTo(0)
				h.replaceState("http://a/?x")
			},
			events: []navEvent{same("http://a/p"), same("http://a/"), same("http://a/?x")},
			want:   []string{"pushed http://a/p", "traversed http://a/", "replaced http://a/?x"},
			docs:   "sss",
		},
		{
			// A router saves the scroll position in the page's entry, then pushes.
			name:   "a replaceState to the page's own URL, then a push",
			ops:    func(h *chromeHistory) { h.push("http://a/next") },
			events: []navEvent{same("http://a/"), same("http://a/next")},
			want:   []string{"replaced http://a/", "pushed http://a/next"},
			docs:   "ss",
		},
		{
			name: "a replaceState to another URL, then a push",
			ops: func(h *chromeHistory) {
				h.replaceState("http://a/?y=1")
				h.push("http://a/next")
			},
			events: []navEvent{same("http://a/?y=1"), same("http://a/next")},
			want:   []string{"replaced http://a/?y=1", "pushed http://a/next"},
			docs:   "ss",
		},
		{
			name: "two replaceStates, then a push",
			ops: func(h *chromeHistory) {
				h.replaceState("http://a/?y=2")
				h.push("http://a/next")
			},
			events: []navEvent{same("http://a/?y=1"), same("http://a/?y=2"), same("http://a/next")},
			want:   []string{"replaced http://a/?y=1", "replaced http://a/?y=2", "pushed http://a/next"},
			docs:   "sss",
		},
		{
			name: "a link to the page's own URL, then a link",
			ops: func(h *chromeHistory) {
				h.replaceEntry("http://a/")
				h.push("http://a/second")
			},
			events: []navEvent{doc("http://a/"), doc("http://a/second")},
			want:   []string{"replaced http://a/", "loaded http://a/second"},
			docs:   "dd",
		},
		{
			name: "a load and a back across documents",
			ops: func(h *chromeHistory) {
				h.push("http://a/b")
				h.goTo(0)
			},
			events: []navEvent{doc("http://a/b"), doc("http://a/")},
			want:   []string{"loaded http://a/b", "traversed http://a/"},
			docs:   "dd",
		},
		{
			name: "a back between two pushed entries of one document",
			ops: func(h *chromeHistory) {
				h.push("http://a/p")
				h.push("http://a/q")
				h.goTo(1)
			},
			events: []navEvent{same("http://a/p"), same("http://a/q"), same("http://a/p")},
			want:   []string{"pushed http://a/p", "pushed http://a/q", "traversed http://a/p"},
			docs:   "sss",
		},
		{
			// The entry the back lands on was made by a pushState, but of a document
			// the tab has left: what comes up is a new document.
			name: "a push, a load and a back across documents to the pushed entry",
			ops: func(h *chromeHistory) {
				h.push("http://a/p")
				h.push("http://a/x")
				h.goTo(1)
			},
			events: []navEvent{same("http://a/p"), doc("http://a/x"), doc("http://a/p")},
			want:   []string{"pushed http://a/p", "loaded http://a/x", "traversed http://a/p"},
			docs:   "sdd",
		},
		{
			name: "a back across documents, then a replaceState in the document it brought up",
			ops: func(h *chromeHistory) {
				h.push("http://a/b")
				h.goTo(0)
				h.replaceState("http://a/?r")
			},
			events: []navEvent{doc("http://a/b"), doc("http://a/"), same("http://a/?r")},
			want:   []string{"loaded http://a/b", "traversed http://a/", "replaced http://a/?r"},
			docs:   "dds",
		},
		{
			name: "a long burst of pushes",
			ops: func(h *chromeHistory) {
				for i := range 30 {
					h.push(fmt.Sprintf("http://a/%d", i))
				}
			},
			events: slices.Collect(func(yield func(navEvent) bool) {
				for i := range 30 {
					if !yield(same(fmt.Sprintf("http://a/%d", i))) {
						return
					}
				}
			}),
			want: slices.Collect(func(yield func(string) bool) {
				for i := range 30 {
					if !yield(fmt.Sprintf("pushed http://a/%d", i)) {
						return
					}
				}
			}),
			docs: strings.Repeat("s", 30),
		},
		{
			// The history read shows a push the burst's events do not include: the
			// read was late. Nothing fits, so each is taken for what it looks like.
			name:   "a history that is ahead of the events",
			ops:    func(h *chromeHistory) { h.push("http://a/p"); h.push("http://a/q") },
			events: []navEvent{same("http://a/p")},
			want:   []string{"pushed http://a/p"},
			docs:   "s",
		},
		{
			name:   "a replaced page that is ahead of the events",
			ops:    func(h *chromeHistory) { h.replaceEntry("http://a/x"); h.push("http://a/y") },
			events: []navEvent{doc("http://a/x")},
			want:   []string{"loaded http://a/x"},
			docs:   "d",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var l navLog
			h := newChromeHistory("http://a/")
			l.baseline("t", h.view(), 1)
			want(t, &l, "loaded http://a/")
			tt.ops(h)
			l.observe("t", tt.events, h.view())
			want(t, &l, slices.Concat([]string{"loaded http://a/"}, tt.want)...)
			wantDocuments(t, &l, "d"+tt.docs)
		})
	}
}

// Chrome keeps 50 entries and drops the oldest on a push, which moves every
// position: the log follows ids, so a push is still a push.
func TestNavLogPastTheHistoryCap(t *testing.T) {
	var l navLog
	h := newChromeHistory("http://a/0")
	l.baseline("t", h.view(), 1)
	for i := range chromeHistoryCap + 5 {
		url := fmt.Sprintf("http://a/%d", i+1)
		h.push(url)
		l.observe("t", []navEvent{same(url)}, h.view())
	}
	// Two pushes in one burst, the oldest entries gone by the read.
	h.push("http://a/x")
	h.push("http://a/y")
	l.observe("t", []navEvent{same("http://a/x"), same("http://a/y")}, h.view())
	if len(h.ids) != chromeHistoryCap {
		t.Fatalf("the history has %d entries, want the cap", len(h.ids))
	}
	entries, _ := l.read(NavigationFilter{})
	for _, e := range entries[1:] {
		if e.Kind != NavigationPushed {
			t.Errorf("entry %d is %s, want pushed", e.Seq, e.Kind)
		}
	}
	h.goTo(0)
	l.observe("t", []navEvent{same(h.urls[0])}, h.view())
	h.replaceState("http://a/m")
	l.observe("t", []navEvent{same("http://a/m")}, h.view())
	entries, _ = l.read(NavigationFilter{})
	if got := entries[len(entries)-2].Kind; got != NavigationTraversed {
		t.Errorf("back past the cap is %s, want traversed", got)
	}
	if got := entries[len(entries)-1].Kind; got != NavigationReplaced {
		t.Errorf("replaceState past the cap is %s, want replaced", got)
	}
}

// The first document of a tab that was created blank replaces its blank entry:
// it is a load, not a replacement.
func TestNavLogFirstDocumentOfABlankTab(t *testing.T) {
	var l navLog
	h := newChromeHistory("")
	l.baseline("t", h.view(), 1)
	want(t, &l) // nothing to log of a blank tab
	h.replaceEntry("http://a/")
	l.observe("t", []navEvent{doc("http://a/")}, h.view())
	want(t, &l, "loaded http://a/")
	wantDocuments(t, &l, "d")
}

// The page a tab is on when the log attaches is its first entry; a reattach
// adds one only if the page changed while the log was away.
func TestNavLogBaseline(t *testing.T) {
	var l navLog
	h := newChromeHistory("http://a/")
	l.baseline("t", h.view(), 1)
	l.baseline("t", h.view(), 2)
	want(t, &l, "loaded http://a/")
	h.push("http://a/next")
	l.baseline("t", h.view(), 3)
	want(t, &l, "loaded http://a/", "loaded http://a/next")
	l.baseline("other", nil, 4) // a history that could not be read adds nothing
	want(t, &l, "loaded http://a/", "loaded http://a/next")

	// A closed tab is forgotten: a new tab with the same id starts over.
	l.forget("t")
	l.baseline("t", h.view(), 5)
	want(t, &l, "loaded http://a/", "loaded http://a/next", "loaded http://a/next")
	wantDocuments(t, &l, "ddd") // a page found on attaching is logged as loaded, so a new document
}

// With no history to compare with, a new document is loaded and a
// same-document navigation pushed; the log recovers on the next read.
func TestNavLogHistoryUnreadable(t *testing.T) {
	var l navLog
	h := newChromeHistory("about:blank")
	l.baseline("t", nil, 1)
	h.push("http://a/")
	l.observe("t", []navEvent{doc("http://a/")}, nil)
	h.push("http://a/p")
	l.observe("t", []navEvent{same("http://a/p")}, nil)
	h.push("http://a/q")
	l.observe("t", []navEvent{same("http://a/q")}, h.view()) // read again, but nothing to compare with yet
	h.replaceState("http://a/r")
	l.observe("t", []navEvent{same("http://a/r")}, h.view())
	want(t, &l, "loaded http://a/", "pushed http://a/p", "pushed http://a/q", "replaced http://a/r")
	// Guessed kinds still carry what the events were.
	wantDocuments(t, &l, "dsss")
}

func TestNavLogReads(t *testing.T) {
	l := navLog{max: 4}
	for i, url := range []string{"http://a/", "http://a/x", "http://a/y"} {
		ev := same(url)
		if i == 0 {
			ev = doc(url)
		}
		ev.ts = int64(100 + i)
		l.observe("a", []navEvent{ev}, nil)
	}
	l.observe("b", []navEvent{{url: "http://b/", crossDoc: true, ts: 200}}, nil)
	l.observe("a", []navEvent{{url: "http://a/z", ts: 201}}, nil)

	entries, drops := l.read(NavigationFilter{})
	if len(entries) != 4 || entries[0].Seq != 2 || entries[3].Seq != 5 {
		t.Fatalf("ring of 4 after 5 entries holds seqs %v", seqs(entries))
	}
	if drops.Total != 1 || drops.InWindow != 1 {
		t.Errorf("drops = %+v, want one dropped", drops)
	}

	after := func(n int) *int { return &n }
	tests := []struct {
		name     string
		f        NavigationFilter
		wantSeqs []int
		drops    int
	}{
		{"tab", NavigationFilter{Tab: "b"}, []int{4}, 0},
		{"after", NavigationFilter{After: after(3)}, []int{4, 5}, 0},
		{"after the newest", NavigationFilter{After: after(5)}, []int{}, 0},
		{"after a dropped entry", NavigationFilter{After: after(0)}, []int{2, 3, 4, 5}, 1},
		{"after, past the drop", NavigationFilter{After: after(1)}, []int{2, 3, 4, 5}, 0},
		{"limit takes the most recent", NavigationFilter{Limit: 2}, []int{4, 5}, 1},
		{"limit after a cursor takes the first", NavigationFilter{After: after(2), Limit: 2}, []int{3, 4}, 0},
		{"since ts", NavigationFilter{SinceTs: 200}, []int{4, 5}, 0},
		// Tab a's document began with seq 1, which the ring dropped; tab b's with 4.
		{"since navigate", NavigationFilter{SinceNavigation: true}, []int{2, 3, 4, 5}, 1},
		{"since navigate of a tab", NavigationFilter{SinceNavigation: true, Tab: "b"}, []int{4}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, drops := l.read(tt.f)
			if !slices.Equal(seqs(got), tt.wantSeqs) {
				t.Errorf("seqs = %v, want %v", seqs(got), tt.wantSeqs)
			}
			if drops.InWindow != tt.drops || drops.Total != 1 {
				t.Errorf("drops = %+v, want total 1, %d in window", drops, tt.drops)
			}
		})
	}
}

// A reader that keeps the last seq it saw and asks for what came after it
// learns from droppedInWindow whether the ring lost entries it had not read: a
// dropped entry at or before its cursor is one it has seen, one after it is lost.
func TestNavLogAfterACursorTheRingPassed(t *testing.T) {
	l := navLog{max: 3}
	for i := range 7 { // seqs 1..7; the ring holds 5, 6, 7
		l.observe("t", []navEvent{{url: fmt.Sprintf("http://a/%d", i), crossDoc: true, ts: int64(i)}}, nil)
	}
	l.observe("other", []navEvent{{url: "http://b/", crossDoc: true, ts: 100}}, nil) // seq 8; the ring holds 6, 7, 8
	cursor := func(n int) *int { return &n }
	tests := []struct {
		name         string
		f            NavigationFilter
		wantSeqs     []int
		wantInWindow int
	}{
		{"a cursor before the dropped entries", NavigationFilter{After: cursor(0)}, []int{6, 7, 8}, 5},
		{"a cursor inside them: what it saw is not lost", NavigationFilter{After: cursor(3)}, []int{6, 7, 8}, 2},
		{"a cursor on the last dropped", NavigationFilter{After: cursor(5)}, []int{6, 7, 8}, 0},
		{"a cursor on the oldest kept", NavigationFilter{After: cursor(6)}, []int{7, 8}, 0},
		{"a limit keeps the first after the cursor and still says what was lost", NavigationFilter{After: cursor(3), Limit: 1}, []int{6}, 2},
		{"one tab's window counts its own entries", NavigationFilter{After: cursor(3), Tab: "t"}, []int{6, 7}, 2},
		{"a tab that lost nothing", NavigationFilter{After: cursor(0), Tab: "other"}, []int{8}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, drops := l.read(tt.f)
			if !slices.Equal(seqs(got), tt.wantSeqs) || drops.InWindow != tt.wantInWindow || drops.Total != 5 {
				t.Errorf("seqs %v, drops %+v; want %v, %d of 5 dropped in the window", seqs(got), drops, tt.wantSeqs, tt.wantInWindow)
			}
		})
	}
}

// Every entry says whether it stayed in the document, as a field that is there
// for false too.
func TestNavigationJSONHasSameDocument(t *testing.T) {
	for _, tt := range []struct {
		n    Navigation
		want string
	}{
		{Navigation{Seq: 1, Tab: "T", URL: "http://a/", Kind: NavigationLoaded, Ts: 5}, `{"seq":1,"tab":"T","url":"http://a/","kind":"loaded","sameDocument":false,"ts":5}`},
		{Navigation{Seq: 2, Tab: "T", URL: "http://a/p", Kind: NavigationTraversed, SameDocument: true, Ts: 6}, `{"seq":2,"tab":"T","url":"http://a/p","kind":"traversed","sameDocument":true,"ts":6}`},
	} {
		got, err := json.Marshal(tt.n)
		if err != nil || string(got) != tt.want {
			t.Errorf("json = %s, %v; want %s", got, err, tt.want)
		}
	}
}

func seqs(entries []Navigation) []int {
	out := make([]int, len(entries))
	for i, e := range entries {
		out[i] = e.Seq
	}
	return out
}

// Since a tab's last document: a same-document navigation does not begin one,
// a reload does.
func TestNavLogSinceNavigation(t *testing.T) {
	var l navLog
	h := newChromeHistory("http://a/")
	l.baseline("t", h.view(), 1)
	h.push("http://a/p")
	l.observe("t", []navEvent{same("http://a/p")}, h.view())
	l.observe("t", []navEvent{doc("http://a/p")}, h.view())
	h.push("http://a/q")
	l.observe("t", []navEvent{same("http://a/q")}, h.view())
	entries, _ := l.read(NavigationFilter{SinceNavigation: true})
	if !slices.Equal(seqs(entries), []int{3, 4}) {
		t.Errorf("since navigate = %v, want the reload and the push after it", entries)
	}
}

func TestParseNavigationEvents(t *testing.T) {
	commit := func(frame string) json.RawMessage {
		return json.RawMessage(`{"frame":` + frame + `,"type":"Navigation"}`)
	}
	tests := []struct {
		name string
		raw  json.RawMessage
		want string
		ok   bool
	}{
		{"main frame", commit(`{"id":"T","url":"http://a/x"}`), "http://a/x", true},
		{"its fragment is part of the URL", commit(`{"id":"T","url":"http://a/x","urlFragment":"#s"}`), "http://a/x#s", true},
		{"a page that did not load is the URL asked for", commit(`{"id":"T","url":"chrome-error://chromewebdata/","unreachableUrl":"http://a/down#s"}`), "http://a/down#s", true},
		{"a child frame is not the tab's", commit(`{"id":"C","parentId":"T","url":"http://a/frame"}`), "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ev, ok := parseNavCommit(tt.raw)
			if ok != tt.ok || ev.url != tt.want || (ok && !ev.crossDoc) {
				t.Errorf("parseNavCommit = %+v, %v; want %q, %v, a new document", ev, ok, tt.want, tt.ok)
			}
		})
	}

	ev, ok := parseNavWithinDocument(json.RawMessage(`{"frameId":"T","url":"http://a/x#h","navigationType":"fragment"}`), "T")
	if !ok || ev.url != "http://a/x#h" || ev.crossDoc {
		t.Errorf("main frame: %+v, %v", ev, ok)
	}
	if _, ok := parseNavWithinDocument(json.RawMessage(`{"frameId":"C","url":"http://a/x#h"}`), "T"); ok {
		t.Error("a same-document navigation of an iframe was taken as the tab's")
	}
}
