// `browser watch`: a change-driven sampler of component queries. `get` reads
// the page once per process; a recorder that wants the page's component state
// over time would have to poll it, and would miss every state shorter than its
// poll period. `watch` stays attached, has the page say when something changed
// (see browser.WatchInstall), reads the queries from one extraction, and
// prints a JSON line only for what differs from the last line printed.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"os/signal"
	"reflect"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/sightmap/sightmap/go/browser"
	"github.com/sightmap/sightmap/go/compquery"
)

// How a read is paced. After a change the page gets watchQuiet of calm so one
// render is one read, but a page that never calms is read after watchMaxChurn
// anyway. A read that the page changed under is repeated up to watchAttempts
// times, then accepted.
const (
	watchQuiet        = 15 * time.Millisecond
	watchMaxChurn     = 100 * time.Millisecond
	watchAttempts     = 5
	watchRetryOutage  = 100 * time.Millisecond
	watchReadTimeout  = 10 * time.Second
	defaultHeartbeat  = 250 * time.Millisecond
	watchReasonMaxLen = 200
)

// watchRows is one query's matches in document order, each as the printed
// properties of that match.
type watchRows []map[string]string

// watcher decides what `watch` prints. It knows nothing of the browser: it is
// fed the reads (and the failures to read) and returns the JSON lines. A query
// prints when it has no known state (the first read, and the first read after
// a gap or a replaced document: nothing is known across those) or when its
// rows differ from what was last printed for it.
type watcher struct {
	queries []string
	last    map[string]watchRows // by query; absent: nothing known
	inGap   bool
	// lastRead is the midpoint (Unix ms) of the last successful read, 0 before
	// the first: the time up to which the printed samples are known to describe
	// the page. A gap and the end carry it, because the page may have changed
	// between the last good read and the failure or the stop.
	lastRead int64
	// docID is the in-page observer's identity on the last successful read
	// (see Document), "" before the first.
	docID string
	// fresh is set while the next read follows a discontinuity: the very first
	// read, the first after a gap, the first on a replaced document. That read's
	// samples all carry `"fresh":true` (and `"prev"`, when a read succeeded
	// before), so a consumer does not take the difference between the rows
	// before and after as a change: across a discontinuity nothing is known.
	fresh bool
}

func newWatcher(queries []string) *watcher {
	return &watcher{queries: queries, last: map[string]watchRows{}, fresh: true}
}

// Start is the first line.
func (w *watcher) Start(at int64) string { return fmt.Sprintf(`{"at":%d,"start":true}`, at) }

// End is the last line, on a clean stop.
func (w *watcher) End(at int64) string {
	return fmt.Sprintf(`{"at":%d,"end":true%s}`, at, w.lastField())
}

// lastField is `,"last":N` once a read has succeeded, else nothing: before the
// first read no state is known, so there is no time to end an interval at.
func (w *watcher) lastField() string {
	if w.lastRead == 0 {
		return ""
	}
	return fmt.Sprintf(`,"last":%d`, w.lastRead)
}

// NewDocument forgets what was printed, so the next read prints every query,
// marked fresh: the page was replaced, and an unchanged-looking state is a
// different one.
func (w *watcher) NewDocument() {
	w.last = map[string]watchRows{}
	w.fresh = true
}

// Document says which document the next read came from, by its observer's
// identity (browser.WatchState.ID). A different identity than the last read's
// is a replaced document, a discontinuity like a reload: nothing printed from
// the old one is known to hold. The identity, not whether the observer had to
// be installed, is what catches a page restored from the back/forward cache,
// which keeps its observer and its window.
func (w *watcher) Document(id string) {
	if w.docID != "" && w.docID != id {
		w.NewDocument()
	}
	w.docID = id
}

// Gap reports that the page could not be read. It prints once per outage, and
// it makes the read after the outage print everything.
func (w *watcher) Gap(at int64, reason string) []string {
	w.NewDocument()
	if w.inGap {
		return nil
	}
	w.inGap = true
	return []string{fmt.Sprintf(`{"at":%d,"gap":true,"reason":%s%s}`, at, jsonString(reason), w.lastField())}
}

// Sample takes one successful read (at is its midpoint, Unix ms; reads maps a
// query to its rows, a query that matched nothing to no rows) and returns the
// sample lines for the queries that need one, in the order the queries were
// given. Every line of one read carries that read's `at`: one extraction
// serves all the queries, so the batch is one instant. After a discontinuity
// (see fresh) every query prints, each marked `"fresh":true` and, when an
// earlier read succeeded, `"prev"`: that read's midpoint, the time up to which
// the previous timeline is valid. An ordinary change-driven read carries
// neither.
func (w *watcher) Sample(at int64, reads map[string]watchRows) []string {
	w.inGap = false
	marks := ""
	if w.fresh {
		marks = `,"fresh":true`
		if w.lastRead != 0 {
			marks += fmt.Sprintf(`,"prev":%d`, w.lastRead)
		}
		w.fresh = false
	}
	w.lastRead = at
	var out []string
	for _, q := range w.queries {
		rows := reads[q]
		if rows == nil {
			rows = watchRows{}
		}
		if prev, known := w.last[q]; known && reflect.DeepEqual(prev, rows) {
			continue
		}
		w.last[q] = rows
		rb, _ := marshalNoEscape(rows) // sorted keys; [] for no rows
		out = append(out, fmt.Sprintf(`{"at":%d,"query":%s,"rows":%s%s}`, at, jsonString(q), rb, marks))
	}
	return out
}

func jsonString(s string) string {
	b, _ := marshalNoEscape(s)
	return string(b)
}

// marshalNoEscape is json.Marshal without HTML escaping, so a query like
// `A > B` stays readable.
func marshalNoEscape(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// watchFields is the properties each query reports: the shared --props list
// followed by the query's own --props-for entries (QUERY=a,b,c; the list is
// after the last "=", since a query may contain one), without repeats. A
// --props-for naming a query that was not given is an error, which catches a
// typo that would otherwise silently ask for nothing.
func watchFields(queries, shared, perQuery []string) (map[string][]string, error) {
	own := map[string][]string{}
	for _, spec := range perQuery {
		i := strings.LastIndex(spec, "=")
		if i <= 0 {
			return nil, fmt.Errorf("watch: --props-for wants QUERY=a,b,c, got %q", spec)
		}
		q := spec[:i]
		if !slices.Contains(queries, q) {
			return nil, fmt.Errorf("watch: --props-for %q names a query that was not given (queries: %s)", q, strings.Join(queries, ", "))
		}
		own[q] = append(own[q], splitList(spec[i+1:])...)
	}
	out := make(map[string][]string, len(queries))
	for _, q := range queries {
		var fs []string
		for _, f := range append(slices.Clone(shared), own[q]...) {
			if !slices.Contains(fs, f) {
				fs = append(fs, f)
			}
		}
		out[q] = fs
	}
	return out, nil
}

// watchRow projects one match for printing. With fields it is those fields, as
// `get --props` reads them, leaving out what the component lacks. Without, it
// is the component's name, every corpus property and the text (whole: a clip
// would hide a change past it), and `focused` when it holds focus.
func watchRow(n componentState, fields []string) map[string]string {
	row := map[string]string{}
	if len(fields) == 0 {
		row["component"] = n.Component
		maps.Copy(row, n.Props)
		if n.Text != "" {
			row["text"] = n.Text
		}
		if _, own := n.Props["focused"]; n.Focused && !own {
			row["focused"] = "true"
		}
		return row
	}
	for _, f := range fields {
		if v, ok := field(n, f); ok {
			row[f] = v
		}
	}
	return row
}

func runWatch(args []string) error {
	fs := flag.NewFlagSet("watch", flag.ContinueOnError)
	addrFlag := fs.String("addr", "", "CDP address (default: the session for --sightmap-dir)")
	tabFlag := fs.String("tab", "", "Target tab ID (from 'browser start' output)")
	sightmapDirFlag := fs.String("sightmap-dir", ".sightmap", "Path to .sightmap/ dir")
	propsFlag := fs.String("props", "", "Comma-separated properties to report for every query (default: the component, all its properties and text; 'text', 'value', 'visible' and 'focused' work too; 'Component.property', like 'Row.group', reads the nearest enclosing component of that name)")
	var propsFor multiFlag
	fs.Var(&propsFor, "props-for", "QUERY=a,b,c: properties for that query too, on top of --props (repeatable; QUERY exactly as given)")
	forFlag := fs.Duration("for", 0, "Stop after this long (default: run until SIGINT or SIGTERM)")
	heartbeatFlag := fs.Duration("heartbeat", defaultHeartbeat, "Read again after this long with no change seen, for what no mutation or event shows (a computed style)")
	queries, err := parseFlagsAroundArgs(fs, args)
	if err != nil {
		return err
	}
	if len(queries) == 0 {
		return errors.New("usage: browser watch QUERY... [--props a,b,c] [--props-for QUERY=a,b]... [--for DURATION] [--heartbeat DURATION]\n" +
			"  stays attached and prints one JSON line for each change in the queries' matches, until SIGINT/SIGTERM or --for:\n" +
			"    {\"at\":MS,\"start\":true}   {\"at\":MS,\"query\":Q,\"rows\":[{\"prop\":\"value\"}]}   (after a discontinuity also \"fresh\":true,\"prev\":MS)   {\"at\":MS,\"gap\":true,\"reason\":R,\"last\":MS}   {\"at\":MS,\"end\":true,\"last\":MS}\n" +
			"  QUERY: a component query exactly as `get` takes it (IssueRow, Row[id=7], ViewBar Tab#1)\n" +
			"  examples: watch 'TodoRow' 'NewTodo' --props text,checked,value --for 30s")
	}
	if *heartbeatFlag <= 0 {
		return errors.New("watch: --heartbeat must be positive")
	}
	var uniq []string
	for _, qs := range queries {
		if _, err := compquery.ParseQuery(qs); err != nil {
			return err
		}
		if qs == "page" {
			return errors.New("watch: 'page' is not a component query; watch reads components")
		}
		if !slices.Contains(uniq, qs) {
			uniq = append(uniq, qs)
		}
	}
	fields, err := watchFields(uniq, splitList(*propsFlag), propsFor)
	if err != nil {
		return err
	}

	conn, err := browser.Connect(resolveCDPAddr(*addrFlag, *sightmapDirFlag), *tabFlag)
	if err != nil {
		return err
	}
	defer conn.Close()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if *forFlag > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, *forFlag)
		defer cancel()
	}

	return watchLoop(ctx, conn, *sightmapDirFlag, uniq, fields, *heartbeatFlag, os.Stdout)
}

// watchLoop reads the queries whenever the page changes and writes the lines
// the watcher decides on to out, one write per line (so an unbuffered os.Stdout
// flushes each at once), until ctx ends. It returns nil after a clean stop.
func watchLoop(ctx context.Context, conn *browser.CDPConn, sightmapDir string, queries []string, fields map[string][]string, heartbeat time.Duration, out io.Writer) error {
	parsed := make(map[string]*compquery.Query, len(queries))
	for _, qs := range queries {
		q, err := compquery.ParseQuery(qs)
		if err != nil {
			return err
		}
		parsed[qs] = q
	}
	emit := func(lines ...string) error {
		for _, l := range lines {
			if _, err := io.WriteString(out, l+"\n"); err != nil {
				return err
			}
		}
		return nil
	}
	w := newWatcher(queries)
	if err := emit(w.Start(nowMs())); err != nil {
		return err
	}
	for ctx.Err() == nil {
		rd, err := readConsistent(ctx, conn, sightmapDir)
		if err != nil {
			if ctx.Err() != nil {
				break
			}
			if err := emit(w.Gap(nowMs(), watchReason(err))...); err != nil {
				return err
			}
			sleepCtx(ctx, watchRetryOutage)
			continue
		}
		if rd.replaced {
			w.NewDocument()
		}
		w.Document(rd.id)
		reads := make(map[string]watchRows, len(queries))
		for _, qs := range queries {
			rows := watchRows{}
			for _, n := range rd.ex.state(parsed[qs]).Nodes {
				rows = append(rows, watchRow(n, fields[qs]))
			}
			reads[qs] = rows
		}
		if err := emit(w.Sample(rd.at, reads)...); err != nil {
			return err
		}
		// A wait that fails (the document went away under it) just brings the
		// next read, which finds the new document or reports the gap.
		if _, _, err := browser.WatchWait(ctx, conn, rd.counter, heartbeat, watchQuiet, watchMaxChurn); err != nil && ctx.Err() == nil {
			sleepCtx(ctx, 20*time.Millisecond)
		}
	}
	return emit(w.End(nowMs()))
}

// watchRead is one consistent read: the extraction, the observer's counter
// and identity from before it, when it was taken (midpoint, Unix ms), and
// whether the document was replaced by another while it was being read.
type watchRead struct {
	ex       *extraction
	counter  int64
	id       string
	at       int64
	replaced bool
}

// readAttempt is one try at a read (see readOnce), split out so retryRead can
// be tested without a browser.
type readAttempt func(ctx context.Context) (rd *watchRead, replaced, moved bool, err error)

// readConsistent reads the page so that what it returns is one state: the
// observer's counter is read, the components are extracted once, and the
// counter is read again. If it moved the page changed during the read, and the
// read is repeated, up to watchAttempts times, after which the last one is
// accepted (its counter is the one from before it, so the wait that follows
// returns at once and the next read catches up). A last attempt that saw the
// document replaced is not accepted: it holds the outgoing document's rows,
// which would be published as a fresh baseline of a document never sampled, so
// it is an error (the loop reports a gap and reads again).
func readConsistent(ctx context.Context, conn *browser.CDPConn, sightmapDir string) (*watchRead, error) {
	return retryRead(ctx, func(ctx context.Context) (*watchRead, bool, bool, error) {
		return readOnce(ctx, conn, sightmapDir)
	})
}

func retryRead(ctx context.Context, once readAttempt) (*watchRead, error) {
	replacedBefore := false
	var rd *watchRead
	for attempt := 0; attempt < watchAttempts; attempt++ {
		rctx, cancel := context.WithTimeout(ctx, watchReadTimeout)
		rd2, replaced, moved, err := once(rctx)
		cancel()
		if err != nil {
			return nil, err
		}
		if replaced && attempt == watchAttempts-1 {
			return nil, errors.New("the document kept being replaced while it was read")
		}
		replacedBefore = replacedBefore || replaced
		rd2.replaced = replacedBefore
		rd = rd2
		if !moved {
			break
		}
	}
	return rd, nil
}

// readOnce is one attempt. replaced says the document changed under the read
// (the observer's identity after the extraction is not the one before it);
// moved, that the counter did or the document was replaced.
func readOnce(ctx context.Context, conn *browser.CDPConn, sightmapDir string) (rd *watchRead, replaced, moved bool, err error) {
	s0, err := browser.WatchInstall(ctx, conn)
	if err != nil {
		return nil, false, false, err
	}
	t0 := time.Now()
	ex, err := readExtraction(ctx, conn, sightmapDir)
	if err != nil {
		return nil, false, false, err
	}
	t1 := time.Now()
	s1, err := browser.WatchInstall(ctx, conn)
	if err != nil {
		return nil, false, false, err
	}
	rd = &watchRead{ex: ex, counter: s0.N, id: s0.ID, at: (t0.UnixMilli() + t1.UnixMilli()) / 2}
	replaced = s1.ID != s0.ID
	return rd, replaced, replaced || s1.N != s0.N, nil
}

// watchReason is the first line of err, bounded: what a gap says.
func watchReason(err error) string {
	s, _, _ := strings.Cut(err.Error(), "\n")
	return clip(s, watchReasonMaxLen)
}

func nowMs() int64 { return time.Now().UnixMilli() }

func sleepCtx(ctx context.Context, d time.Duration) {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
	case <-t.C:
	}
}
