package main

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func rows(rs ...map[string]string) watchRows { return watchRows(rs) }

func TestWatcherFirstReadPrintsEveryQueryInOrder(t *testing.T) {
	w := newWatcher([]string{"Row", "Input"})
	got := w.Sample(10, map[string]watchRows{
		"Input": rows(map[string]string{"value": ""}),
		"Row":   rows(map[string]string{"text": "a", "id": "1"}),
	})
	want := []string{
		`{"at":10,"query":"Row","rows":[{"id":"1","text":"a"}],"fresh":true}`,
		`{"at":10,"query":"Input","rows":[{"value":""}],"fresh":true}`,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q\nwant %q", got, want)
	}
}

func TestWatcherPrintsOnlyWhatChanged(t *testing.T) {
	w := newWatcher([]string{"Row", "Input"})
	r1 := rows(map[string]string{"text": "a"})
	in := rows(map[string]string{"value": "x"})
	w.Sample(1, map[string]watchRows{"Row": r1, "Input": in})

	if got := w.Sample(2, map[string]watchRows{"Row": r1, "Input": in}); len(got) != 0 {
		t.Fatalf("no change printed %q", got)
	}
	r2 := rows(map[string]string{"text": "a"}, map[string]string{"text": "b"})
	got := w.Sample(3, map[string]watchRows{"Row": r2, "Input": in})
	want := []string{`{"at":3,"query":"Row","rows":[{"text":"a"},{"text":"b"}]}`}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q want %q", got, want)
	}
	// A change in row order is a change.
	r3 := rows(map[string]string{"text": "b"}, map[string]string{"text": "a"})
	if got := w.Sample(4, map[string]watchRows{"Row": r3, "Input": in}); len(got) != 1 {
		t.Fatalf("reorder printed %q", got)
	}
}

func TestWatcherEmptyRowsAreAnObservedAbsence(t *testing.T) {
	w := newWatcher([]string{"Row"})
	got := w.Sample(1, map[string]watchRows{}) // the query matched nothing
	if want := []string{`{"at":1,"query":"Row","rows":[],"fresh":true}`}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q want %q", got, want)
	}
	if got := w.Sample(2, map[string]watchRows{"Row": watchRows{}}); len(got) != 0 {
		t.Fatalf("still empty printed %q", got)
	}
	got = w.Sample(3, map[string]watchRows{"Row": rows(map[string]string{"text": "a"})})
	if want := []string{`{"at":3,"query":"Row","rows":[{"text":"a"}]}`}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q want %q", got, want)
	}
	got = w.Sample(4, nil)
	if want := []string{`{"at":4,"query":"Row","rows":[]}`}; !reflect.DeepEqual(got, want) {
		t.Fatalf("back to empty: got %q want %q", got, want)
	}
}

func TestWatcherGapPrintsOncePerOutageAndRecoveryReemitsEverything(t *testing.T) {
	w := newWatcher([]string{"Row", "Input"})
	r := rows(map[string]string{"text": "a"})
	in := rows(map[string]string{"value": "x"})
	w.Sample(1, map[string]watchRows{"Row": r, "Input": in})

	got := w.Gap(2, "navigation in flight")
	if want := []string{`{"at":2,"gap":true,"reason":"navigation in flight","last":1}`}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q want %q", got, want)
	}
	if got := w.Gap(3, "still failing"); len(got) != 0 {
		t.Fatalf("second gap of one outage printed %q", got)
	}
	// Recovered with the very same state: both queries print anyway.
	got = w.Sample(4, map[string]watchRows{"Row": r, "Input": in})
	if len(got) != 2 || !strings.Contains(got[0], `"query":"Row"`) || !strings.Contains(got[1], `"query":"Input"`) {
		t.Fatalf("recovery printed %q", got)
	}
	// And a later outage is announced again.
	if got := w.Gap(5, "closed"); len(got) != 1 {
		t.Fatalf("new outage printed %q", got)
	}
}

func TestWatcherNewDocumentReemitsEverything(t *testing.T) {
	w := newWatcher([]string{"Row"})
	r := rows(map[string]string{"text": "a"})
	w.Sample(1, map[string]watchRows{"Row": r})
	w.NewDocument()
	if got := w.Sample(2, map[string]watchRows{"Row": r}); len(got) != 1 {
		t.Fatalf("replaced document printed %q", got)
	}
}

func TestWatcherLinesAreSortedKeysAndUnescaped(t *testing.T) {
	w := newWatcher([]string{"A > B"})
	got := w.Sample(7, map[string]watchRows{"A > B": rows(map[string]string{"z": "<1>", "a": "q\"x"})})
	want := []string{`{"at":7,"query":"A > B","rows":[{"a":"q\"x","z":"<1>"}],"fresh":true}`}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q want %q", got, want)
	}
	if w.Start(1) != `{"at":1,"start":true}` || w.End(9) != `{"at":9,"end":true,"last":7}` {
		t.Fatalf("start/end lines: %s %s", w.Start(1), w.End(9))
	}
}

func TestWatchRowProjection(t *testing.T) {
	n := componentState{Component: "Todo", Props: map[string]string{"title": "x"}, Text: "x done", Visible: true, Focused: true}
	if got, want := watchRow(n, []string{"title", "visible", "focused", "nope"}),
		map[string]string{"title": "x", "visible": "true", "focused": "true"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
	if got, want := watchRow(n, nil), map[string]string{"component": "Todo", "title": "x", "text": "x done", "focused": "true"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
	// A corpus property named like a built-in wins.
	n.Props = map[string]string{"value": "corpus"}
	if got := watchRow(n, []string{"value"}); got["value"] != "corpus" {
		t.Fatalf("got %v", got)
	}
}

// A gap and the end say up to when the printed samples are known to hold: the
// midpoint of the last successful read, including reads that printed nothing.
func TestWatcherGapAndEndCarryTheLastSuccessfulRead(t *testing.T) {
	w := newWatcher([]string{"Row"})
	if got := w.Gap(5, "no corpus match yet"); got[0] != `{"at":5,"gap":true,"reason":"no corpus match yet"}` {
		t.Fatalf("a gap before any read has no last: %q", got)
	}
	r := rows(map[string]string{"text": "a"})
	w.Sample(10, map[string]watchRows{"Row": r})
	w.Sample(20, map[string]watchRows{"Row": r}) // unchanged: prints nothing, but it was read
	if got := w.Gap(30, "closed"); got[0] != `{"at":30,"gap":true,"reason":"closed","last":20}` {
		t.Fatalf("gap = %q", got)
	}
	w.Gap(31, "closed") // the same outage: nothing, and last does not move
	if got := w.End(40); got != `{"at":40,"end":true,"last":20}` {
		t.Fatalf("end after a gap = %q", got)
	}
	if got := newWatcher([]string{"Row"}).End(3); got != `{"at":3,"end":true}` {
		t.Fatalf("end before any read = %q", got)
	}
}

// One read is one instant: every line it prints has the same at.
func TestWatcherOneReadOneAt(t *testing.T) {
	w := newWatcher([]string{"A", "B", "C"})
	got := w.Sample(42, map[string]watchRows{"A": rows(map[string]string{"x": "1"})})
	if len(got) != 3 {
		t.Fatalf("got %q", got)
	}
	for _, l := range got {
		if !strings.HasPrefix(l, `{"at":42,`) {
			t.Fatalf("line %q is not at 42", l)
		}
	}
}

func TestWatchFields(t *testing.T) {
	qs := []string{"Row", "Field[name=a=b]", "Toast"}
	got, err := watchFields(qs, []string{"text"}, []string{"Row=id,text", "Field[name=a=b]=value", "Row=group"})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]string{
		"Row":             {"text", "id", "group"}, // shared first, then its own, no repeats
		"Field[name=a=b]": {"text", "value"},       // the list is after the last =
		"Toast":           {"text"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v\nwant %v", got, want)
	}
	for _, bad := range []string{"Row", "=id", "Nope=id"} {
		if _, err := watchFields(qs, nil, []string{bad}); err == nil {
			t.Errorf("--props-for %q was accepted", bad)
		}
	}
}

// freshLines are the samples of a batch, with the marks they carry.
func marks(t *testing.T, lines []string) (fresh []bool, prev []float64) {
	t.Helper()
	for _, l := range lines {
		var m map[string]any
		if err := json.Unmarshal([]byte(l), &m); err != nil {
			t.Fatal(err)
		}
		f, _ := m["fresh"].(bool)
		fresh = append(fresh, f)
		p, _ := m["prev"].(float64)
		prev = append(prev, p)
		if _, has := m["fresh"]; has && !f {
			t.Fatalf("fresh printed false in %s", l)
		}
		if _, hasPrev := m["prev"]; hasPrev && !f {
			t.Fatalf("prev without fresh in %s", l)
		}
	}
	return
}

func TestWatcherFreshMarksTheFirstReadWithoutPrev(t *testing.T) {
	w := newWatcher([]string{"A", "B"})
	got := w.Sample(10, map[string]watchRows{"A": rows(map[string]string{"x": "1"})})
	if len(got) != 2 {
		t.Fatalf("got %q", got)
	}
	for _, l := range got {
		if !strings.HasSuffix(l, `,"fresh":true}`) || strings.Contains(l, `"prev"`) {
			t.Fatalf("first read line %q: want fresh and no prev", l)
		}
	}
}

func TestWatcherOrdinaryChangeCarriesNeitherMark(t *testing.T) {
	w := newWatcher([]string{"A"})
	w.Sample(10, map[string]watchRows{"A": rows(map[string]string{"x": "1"})})
	got := w.Sample(20, map[string]watchRows{"A": rows(map[string]string{"x": "2"})})
	if want := []string{`{"at":20,"query":"A","rows":[{"x":"2"}]}`}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestWatcherFreshAfterAGapPointsAtTheGapsLast(t *testing.T) {
	w := newWatcher([]string{"A", "B"})
	r := rows(map[string]string{"x": "1"})
	w.Sample(10, map[string]watchRows{"A": r, "B": r})
	w.Sample(20, map[string]watchRows{"A": r, "B": r})
	gap := w.Gap(30, "navigating")
	if !strings.Contains(gap[0], `"last":20`) {
		t.Fatalf("gap = %q", gap)
	}
	w.Gap(35, "navigating") // same outage
	got := w.Sample(40, map[string]watchRows{"A": r, "B": r})
	fresh, prev := marks(t, got)
	if len(got) != 2 || !fresh[0] || !fresh[1] || prev[0] != 20 || prev[1] != 20 {
		t.Fatalf("recovery batch %q: want both fresh with prev 20", got)
	}
	want := `{"at":40,"query":"A","rows":[{"x":"1"}],"fresh":true,"prev":20}`
	if got[0] != want {
		t.Fatalf("got %q want %q", got[0], want)
	}
	// And the read after that is ordinary again.
	if got := w.Sample(50, map[string]watchRows{"A": rows(map[string]string{"x": "2"}), "B": r}); len(got) != 1 || strings.Contains(got[0], "fresh") {
		t.Fatalf("after recovery: %q", got)
	}
}

// A replaced document is a discontinuity even when the new page's rows equal
// the old ones: everything is printed again, fresh, with prev the last read on
// the old document.
func TestWatcherReplacedDocumentIsFreshEvenWithEqualRows(t *testing.T) {
	w := newWatcher([]string{"A", "B"})
	r := rows(map[string]string{"x": "1"})
	w.Sample(10, map[string]watchRows{"A": r, "B": r})
	w.Sample(15, map[string]watchRows{"A": r, "B": r})
	w.NewDocument()
	got := w.Sample(25, map[string]watchRows{"A": r, "B": r})
	fresh, prev := marks(t, got)
	if len(got) != 2 || !fresh[0] || !fresh[1] || prev[0] != 15 || prev[1] != 15 {
		t.Fatalf("got %q: want two fresh lines with prev 15", got)
	}
	if !strings.HasPrefix(got[0], `{"at":25,`) || !strings.HasPrefix(got[1], `{"at":25,`) {
		t.Fatalf("one batch, one at: %q", got)
	}
}
