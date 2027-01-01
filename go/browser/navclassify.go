package browser

import "slices"

// Working out how each navigation of a burst came about from the session
// history before and after it. The approach and its limits are described in
// navlog.go.

// historyView is a tab's session history as the log tracks it: the ids and
// URLs of its entries, oldest first, and which one is current.
type historyView struct {
	ids  []int
	urls []string
	cur  int // index of the current entry
}

func (v historyView) currentID() int     { return v.ids[v.cur] }
func (v historyView) currentURL() string { return v.urls[v.cur] }

// viewOf is the tracked form of a history read from Chrome; ok is false for a
// history with no current entry.
func viewOf(h navHistory) (historyView, bool) {
	if h.CurrentIndex < 0 || h.CurrentIndex >= len(h.Entries) {
		return historyView{}, false
	}
	v := historyView{ids: make([]int, len(h.Entries)), urls: make([]string, len(h.Entries)), cur: h.CurrentIndex}
	for i, e := range h.Entries {
		v.ids[i], v.urls[i] = e.ID, e.URL
	}
	return v, true
}

// navEvent is one committed navigation of a tab's main frame.
type navEvent struct {
	url      string
	crossDoc bool  // a new document (Page.frameNavigated), not the same one
	ts       int64 // unix milliseconds, when the event arrived
}

// fallbackKind is what a navigation is taken for when the history cannot say: a
// new document is loaded, a same-document navigation pushed.
func fallbackKind(ev navEvent) NavigationKind {
	if ev.crossDoc {
		return NavigationLoaded
	}
	return NavigationPushed
}

// simHistory is a history being replayed: the entries the navigations of a
// burst leave behind. An entry the replay creates has a negative id.
type simHistory struct {
	ids     []int
	urls    []string
	touched []bool // the replay set the entry's URL
	cur     int
	fresh   int // the last placeholder id handed out
}

func newSim(v historyView) simHistory {
	return simHistory{ids: slices.Clone(v.ids), urls: slices.Clone(v.urls), touched: make([]bool, len(v.ids)), cur: v.cur}
}

func (s simHistory) clone() simHistory {
	s.ids, s.urls, s.touched = slices.Clone(s.ids), slices.Clone(s.urls), slices.Clone(s.touched)
	return s
}

// visit puts url on the current entry.
func (s *simHistory) visit(url string) {
	s.urls[s.cur] = url
	s.touched[s.cur] = true
}

// push adds an entry after the current one, which drops the ones that followed.
func (s *simHistory) push(url string) {
	n := s.cur + 1
	s.ids, s.urls, s.touched = append(s.ids[:n], 0), append(s.urls[:n], ""), append(s.touched[:n], false)
	s.fresh--
	s.ids[n] = s.fresh
	s.cur = n
	s.visit(url)
}

// chromeHistoryCap is how many entries Chrome keeps in a tab's history; past it
// a push drops the oldest.
const chromeHistoryCap = 50

// navSearchBudget bounds the replays a search tries. A burst of a few
// navigations needs a handful.
const navSearchBudget = 20000

// classify says how each of a burst of navigations came about, given the
// history tracked before the burst and the one read after it: the sequence of
// pushes, replacements and traversals that turns one into the other, each ending
// at the URL its event reported. Two sequences can agree on the entries and
// differ in the URLs a navigation left: the one whose entries have the URLs the
// history read has fewest disagreements, and the first found (replacements,
// then pushes) wins a tie. ok is false when no sequence leads to the history
// read, which then is not the result of these navigations alone.
func classify(prev historyView, events []navEvent, now historyView) (kinds []NavigationKind, ok bool) {
	search := navSearch{prev: prev, now: now, events: events, budget: navSearchBudget}
	for _, id := range now.ids {
		if !slices.Contains(prev.ids, id) {
			search.newEntries++
		}
	}
	search.walk(0, newSim(prev), nil)
	return search.best, search.best != nil
}

type navSearch struct {
	prev, now  historyView
	events     []navEvent
	newEntries int // entries of now that prev does not have
	budget     int
	best       []NavigationKind
	bestCost   int
}

// walk replays events[i:] from the history s, having got there by kinds.
func (n *navSearch) walk(i int, s simHistory, kinds []NavigationKind) {
	if n.budget--; n.budget < 0 || (n.best != nil && n.bestCost == 0) {
		return
	}
	// Each navigation makes at most one entry, so a replay that cannot make the
	// entries the history read has (and that it has not made yet) is a dead end.
	created := 0
	for _, id := range s.ids {
		if id < 0 {
			created++
		}
	}
	if n.newEntries > created+len(n.events)-i {
		return
	}
	if i == len(n.events) {
		if cost, ok := n.fit(s); ok && (n.best == nil || cost < n.bestCost) {
			n.best, n.bestCost = kinds, cost
		}
		return
	}
	ev := n.events[i]
	next := func(s simHistory, kind NavigationKind) { n.walk(i+1, s, append(slices.Clone(kinds), kind)) }

	// The page's entry stays (a replaceState, a reload, a fragment replaced).
	blank := isBlankURL(s.urls[s.cur])
	stay := s.clone()
	stay.visit(ev.url)
	switch {
	case !ev.crossDoc:
		next(stay, NavigationReplaced)
	case blank:
		next(stay, NavigationLoaded)
	default:
		next(stay, NavigationReloaded)
	}
	// A new entry after it.
	pushed := s.clone()
	pushed.push(ev.url)
	next(pushed, fallbackKind(ev))
	// A new document in the entry's place, under a new id.
	if ev.crossDoc {
		replaced := s.clone()
		replaced.fresh--
		replaced.ids[replaced.cur] = replaced.fresh
		replaced.visit(ev.url)
		if blank {
			next(replaced, NavigationLoaded)
		} else {
			next(replaced, NavigationReplaced)
		}
	}
	// Another entry, at the URL the event reported.
	for j, url := range s.urls {
		if j != s.cur && url == ev.url {
			moved := s.clone()
			moved.cur = j
			next(moved, NavigationTraversed)
		}
	}
}

// fit compares a replayed history with the one read. It matches when they have
// the same entries (an entry the replay created is one the tracked history did
// not have, and the oldest entries can be gone: Chrome keeps 50) and the same
// current one. The cost is how many entries the replay set a URL on that the
// history read has another at.
func (n *navSearch) fit(s simHistory) (cost int, ok bool) {
	gone := len(s.ids) - len(n.now.ids) // entries Chrome dropped off the front
	if gone < 0 || (gone > 0 && len(n.now.ids) != chromeHistoryCap) || s.cur-gone != n.now.cur {
		return 0, false
	}
	for i, id := range n.now.ids {
		j := i + gone
		if s.ids[j] >= 0 && s.ids[j] != id || s.ids[j] < 0 && slices.Contains(n.prev.ids, id) {
			return 0, false
		}
		if s.touched[j] && s.urls[j] != n.now.urls[i] {
			cost++
		}
	}
	return cost, true
}
