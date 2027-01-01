package browser

import (
	"encoding/json"
	"slices"
	"testing"
)

// simHistory is a tab's session history as Chrome keeps it: entry ids that
// are never reused, a current entry, and a cap on the entries that drops the
// oldest. Each operation is one navigation; view is what getNavigationHistory
// would answer then.
type simHistory struct {
	nextID int
	ids    []int
	cur    int
	max    int
}

func newSimHistory() *simHistory {
	return &simHistory{nextID: 1, ids: []int{1}, max: 50}
}

// push adds an entry after the current one, dropping the entries that followed it.
func (h *simHistory) push() {
	h.nextID++
	h.ids = append(h.ids[:h.cur+1], h.nextID)
	h.cur++
	if over := len(h.ids) - h.max; over > 0 {
		h.ids = h.ids[over:]
		h.cur -= over
	}
}

// replaceSameEntry is a replaceState: the entry keeps its id.
func (h *simHistory) replaceSameEntry() {}

// replaceNewEntry is a navigation that replaces the current entry with a new
// one in the same slot (location.replace, a link to the page's own URL).
func (h *simHistory) replaceNewEntry() {
	h.nextID++
	h.ids[h.cur] = h.nextID
}

func (h *simHistory) goTo(i int) { h.cur = i }

func (h *simHistory) view(url string) historyView {
	return historyView{ids: slices.Clone(h.ids), cur: h.cur, url: url}
}

func viewPtr(v historyView) *historyView { return &v }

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

func doc(url string) navEvent  { return navEvent{url: url, crossDoc: true} }
func same(url string) navEvent { return navEvent{url: url} }

// One navigation per history read: each kind comes out of what the history did.
func TestNavLogClassifiesEachKind(t *testing.T) {
	var l navLog
	h := newSimHistory()
	l.baseline("t", viewPtr(h.view("about:blank")), 1)

	do := func(op func(), ev navEvent) {
		t.Helper()
		op()
		l.observe("t", []navEvent{ev}, viewPtr(h.view(ev.url)))
	}
	do(h.push, doc("http://a/"))                          // typed URL, link, form, browser navigate
	do(h.push, same("http://a/p1"))                       // pushState, or a fragment change
	do(h.replaceSameEntry, same("http://a/p2"))           // replaceState
	do(h.push, same("http://a/p2#h"))                     // location.hash =
	do(func() { h.goTo(h.cur - 1) }, same("http://a/p2")) // history.back() to a same-document entry
	do(func() { h.goTo(h.cur + 1) }, same("http://a/p2#h"))
	do(func() { h.goTo(1) }, doc("http://a/"))   // history.go(-2) to an entry of another document
	do(func() {}, doc("http://a/"))              // location.reload(): same entry, new document
	do(h.replaceNewEntry, doc("http://a/"))      // a link to the page's own URL
	do(h.replaceNewEntry, doc("http://a/other")) // location.replace()
	do(h.push, same("http://a/other?tab=2"))     // pushState from the replaced entry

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
}

// Several navigations can happen before the history is read: the log still
// says what each one was.
func TestNavLogBatches(t *testing.T) {
	tests := []struct {
		name string
		ops  func(h *simHistory) []navEvent
		want []string
	}{
		{
			name: "a router pushes twice and replaces in one task",
			ops: func(h *simHistory) []navEvent {
				h.push()
				h.push()
				h.replaceSameEntry()
				return []navEvent{same("http://a/d1"), same("http://a/d2"), same("http://a/d3")}
			},
			want: []string{"pushed http://a/d1", "pushed http://a/d2", "replaced http://a/d3"},
		},
		{
			name: "a page redirects with replaceState right after it loads",
			ops: func(h *simHistory) []navEvent {
				h.push()
				h.replaceSameEntry()
				return []navEvent{doc("http://a/login"), same("http://a/home")}
			},
			want: []string{"loaded http://a/login", "replaced http://a/home"},
		},
		{
			name: "a reload whose page then rewrites its URL",
			ops: func(h *simHistory) []navEvent {
				h.replaceSameEntry()
				return []navEvent{doc("http://a/"), same("http://a/?page=2")}
			},
			want: []string{"reloaded http://a/", "replaced http://a/?page=2"},
		},
		{
			name: "a push, a back and a replaceState",
			ops: func(h *simHistory) []navEvent {
				h.push()
				h.goTo(h.cur - 1)
				h.replaceSameEntry()
				return []navEvent{same("http://a/p"), same("http://a/"), same("http://a/?x")}
			},
			want: []string{"pushed http://a/p", "traversed http://a/", "replaced http://a/?x"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var l navLog
			h := newSimHistory()
			l.baseline("t", viewPtr(h.view("http://a/")), 1)
			want(t, &l, "loaded http://a/")
			events := tt.ops(h)
			l.observe("t", events, viewPtr(h.view(events[len(events)-1].url)))
			want(t, &l, slices.Concat([]string{"loaded http://a/"}, tt.want)...)
		})
	}
}

// Chrome keeps 50 entries and drops the oldest on a push, which moves every
// position: the log follows ids, so a push is still a push.
func TestNavLogPastTheHistoryCap(t *testing.T) {
	var l navLog
	h := newSimHistory()
	h.max = 3
	l.baseline("t", viewPtr(h.view("http://a/0")), 1)
	for range 5 {
		h.push()
		l.observe("t", []navEvent{same("http://a/n")}, viewPtr(h.view("http://a/n")))
	}
	entries, _ := l.read(NavigationFilter{})
	for _, e := range entries[1:] {
		if e.Kind != NavigationPushed {
			t.Errorf("entry %d is %s, want pushed", e.Seq, e.Kind)
		}
	}
	h.goTo(0)
	l.observe("t", []navEvent{same("http://a/n")}, viewPtr(h.view("http://a/n")))
	h.replaceSameEntry()
	l.observe("t", []navEvent{same("http://a/m")}, viewPtr(h.view("http://a/m")))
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
	h := newSimHistory()
	l.baseline("t", viewPtr(h.view("")), 1)
	want(t, &l) // nothing to log of a blank tab
	h.replaceNewEntry()
	l.observe("t", []navEvent{doc("http://a/")}, viewPtr(h.view("http://a/")))
	want(t, &l, "loaded http://a/")
}

// The page a tab is on when the log attaches is its first entry; a reattach
// adds one only if the page changed while the log was away.
func TestNavLogBaseline(t *testing.T) {
	var l navLog
	h := newSimHistory()
	l.baseline("t", viewPtr(h.view("http://a/")), 1)
	l.baseline("t", viewPtr(h.view("http://a/")), 2)
	want(t, &l, "loaded http://a/")
	h.push()
	l.baseline("t", viewPtr(h.view("http://a/next")), 3)
	want(t, &l, "loaded http://a/", "loaded http://a/next")
	l.baseline("other", nil, 4) // a history that could not be read adds nothing
	want(t, &l, "loaded http://a/", "loaded http://a/next")

	// A closed tab is forgotten: a new tab with the same id starts over.
	l.forget("t")
	l.baseline("t", viewPtr(h.view("http://a/next")), 5)
	want(t, &l, "loaded http://a/", "loaded http://a/next", "loaded http://a/next")
}

// With no history to compare with, a new document is loaded and a
// same-document navigation pushed; the log recovers on the next read.
func TestNavLogHistoryUnreadable(t *testing.T) {
	var l navLog
	h := newSimHistory()
	l.baseline("t", nil, 1)
	h.push()
	l.observe("t", []navEvent{doc("http://a/")}, nil)
	h.push()
	l.observe("t", []navEvent{same("http://a/p")}, nil)
	h.push()
	l.observe("t", []navEvent{same("http://a/q")}, viewPtr(h.view("http://a/q")))
	h.replaceSameEntry()
	l.observe("t", []navEvent{same("http://a/r")}, viewPtr(h.view("http://a/r")))
	want(t, &l, "loaded http://a/", "pushed http://a/p", "pushed http://a/q", "replaced http://a/r")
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
	h := newSimHistory()
	l.baseline("t", viewPtr(h.view("http://a/")), 1)
	h.push()
	l.observe("t", []navEvent{same("http://a/p")}, viewPtr(h.view("http://a/p")))
	l.observe("t", []navEvent{doc("http://a/p")}, viewPtr(h.view("http://a/p")))
	h.push()
	l.observe("t", []navEvent{same("http://a/q")}, viewPtr(h.view("http://a/q")))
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
