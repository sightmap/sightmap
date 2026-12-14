package browser

// evictionLog remembers, per tab, what a bounded ring has dropped from its front.
// A ring forgets the entries it drops, so a query over a window cannot tell, from
// the entries left, that the window once held more: a "no request was sent"
// answer over a window that lost requests would be a guess. The log keeps just
// enough of each drop (its index, when it was seen and which ring it left) to
// count how many fell inside a window.
//
// It is bounded: past maxEvictionMarks per tab the oldest marks go, so a window
// that reaches back past them undercounts. By then the window is so old that
// the count is already a floor.
type evictionLog struct {
	byTab map[string][]evicted
}

// evicted is one entry a ring dropped.
type evicted struct {
	index  int
	ts     int64 // unix milliseconds, as observed
	static bool  // left the static ring (otherwise the main one)
}

// maxEvictionMarks bounds the marks kept per tab.
const maxEvictionMarks = 10000

func (l *evictionLog) add(tab string, e evicted) {
	if l.byTab == nil {
		l.byTab = map[string][]evicted{}
	}
	marks := append(l.byTab[tab], e)
	if over := len(marks) - maxEvictionMarks; over > 0 {
		marks = append(marks[:0:0], marks[over:]...)
	}
	l.byTab[tab] = marks
}

func (l *evictionLog) forget(tab string) { delete(l.byTab, tab) }

// inWindow counts the dropped entries inside a window: of the tab named (every
// tab when ""), seen at or after sinceTs, and, with sinceNav, with an index at
// or after the tab's page-load boundary (navIndex). minIndex, when not -1,
// is that boundary for the one tab named. Entries of the static ring count only
// when the query covered it.
func (l *evictionLog) inWindow(tab string, navIndex map[string]int, sinceNav bool, minIndex int, sinceTs int64, withStatic bool) int {
	n := 0
	count := func(t string, marks []evicted) {
		from := minIndex
		if sinceNav && minIndex < 0 {
			from = navIndex[t]
		}
		for _, m := range marks {
			if (m.static && !withStatic) || m.ts < sinceTs || m.index < from {
				continue
			}
			n++
		}
	}
	if tab != "" {
		count(tab, l.byTab[tab])
		return n
	}
	for t, marks := range l.byTab {
		count(t, marks)
	}
	return n
}
