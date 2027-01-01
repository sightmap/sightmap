// `browser expect`: wait until the page shows what a query says it should.
//
// One wait, over one predicate language. What must hold of a component is written in
// its query (`IssueRow[identifier=WEB-120][group="status:done"]`, `Toast[text*=Reverted]`,
// `Hint[visible=true]`), the one syntax every browser command resolves (see
// cmd_browser_queryprops.go for the names beyond the corpus's own properties). The flags
// say how many matches, whether the component is gone, the page path, and the timing: wait
// up to a timeout, or require the state to hold for a while, or not to hold before a delay.
// Everything else a check might ask (requests, console, storage, the clipboard, history) is
// read with its own command and judged by the caller.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/sightmap/sightmap/go/browser"
	"github.com/sightmap/sightmap/go/compquery"
)

// condition is one thing `expect` waits for. ok reports whether the page
// satisfies it; observed describes what the page shows instead.
type condition struct {
	desc     string
	ok       func(st *pageState) bool
	observed func(st *pageState) string
}

const expectUsage = "usage: browser expect [QUERY] [--count N|>=N|<=N] [--gone] [--url PATH] [--for MS | --not-before MS] [--timeout-ms N]\n" +
	"  waits until the query holds (it matches at least one component, or --count of them, or --gone: none), then prints the matches;\n" +
	"  on timeout prints what it saw and exits 1\n" +
	"  what must hold of a component goes in the query: expect 'Row[id=7][state=done]'   expect Toast[text*=Reverted]\n" +
	"    expect 'Hint[visible=true]'   expect 'Field[focused=true]'   expect 'Board[width>=300]'   expect 'Item[note=\"\"]' (no note)\n" +
	"    the properties are the corpus's, else text, visible, focused, value and the box (x y left top width height right bottom)\n" +
	"  --url PATH    the page's path (no origin or query) equals PATH, or matches it as a glob with *\n" +
	"  --for MS      the state holds at once and keeps holding for MS (a state that must not change yet)\n" +
	"  --not-before MS   the state must not hold until MS have passed, then hold by --timeout-ms (a delay)\n" +
	"  examples: expect InboxRow --count 6   expect PropertyPicker --gone   expect --url /inbox   expect 'Row[id=7]' --for 500"

func runExpect(args []string) error {
	fs := flag.NewFlagSet("expect", flag.ContinueOnError)
	addrFlag := fs.String("addr", "", "CDP address (default: the session for --sightmap-dir)")
	tabFlag := fs.String("tab", "", "Target tab ID (from 'browser start' output)")
	sightmapDirFlag := fs.String("sightmap-dir", ".sightmap", "Path to .sightmap/ dir")
	timeoutMs := fs.Int("timeout-ms", 5000, "How long to wait for the conditions (default 5 000)")
	forMs := fs.Int("for", 0, "The conditions hold at once and keep holding for this many ms (a state that must not change yet)")
	notBeforeMs := fs.Int("not-before", 0, "The conditions must not hold until this many ms have passed, then hold by --timeout-ms (a delay)")
	countFlag := fs.String("count", "", "How many components match: N, >=N or <=N")
	goneFlag := fs.Bool("gone", false, "No component matches")
	urlFlag := fs.String("url", "", "The page path (no origin or query) equals this, or matches it as a glob with *")
	queries, err := parseFlagsAroundArgs(fs, args)
	if err != nil {
		return err
	}
	if len(queries) > 1 {
		return errors.New("expect: one query at a time\n" + expectUsage)
	}
	var q *compquery.Query
	qs := ""
	if len(queries) == 1 {
		qs = queries[0]
		if q, err = compquery.ParseQuery(qs); err != nil {
			return err
		}
	}
	if q == nil && (*countFlag != "" || *goneFlag) {
		return errors.New("expect: --count and --gone need a QUERY\n" + expectUsage)
	}
	if *goneFlag && *countFlag != "" {
		return errors.New("expect: --gone is --count 0; use one of them\n" + expectUsage)
	}

	var conds []condition
	if q != nil && *countFlag == "" && !*goneFlag {
		conds = append(conds, condition{
			desc:     qs + " present",
			ok:       func(st *pageState) bool { return len(st.Nodes) > 0 },
			observed: func(st *pageState) string { return "0 matches" },
		})
	}
	if *countFlag != "" {
		c, err := countCondition(qs, *countFlag)
		if err != nil {
			return err
		}
		conds = append(conds, c)
	}
	if *goneFlag {
		conds = append(conds, condition{
			desc:     qs + " gone",
			ok:       func(st *pageState) bool { return len(st.Nodes) == 0 },
			observed: func(st *pageState) string { return fmt.Sprintf("%d match(es)", len(st.Nodes)) },
		})
	}
	if *urlFlag != "" {
		want := *urlFlag
		conds = append(conds, condition{
			desc:     "url " + want,
			ok:       func(st *pageState) bool { return pathMatches(st.URL, want) },
			observed: func(st *pageState) string { return "url " + st.URL },
		})
	}
	if len(conds) == 0 {
		return errors.New(expectUsage)
	}
	if *forMs > 0 && *notBeforeMs > 0 {
		return errors.New("expect: --for and --not-before don't combine; use two steps")
	}
	if *notBeforeMs > 0 && *notBeforeMs >= *timeoutMs {
		return fmt.Errorf("expect: --not-before %d needs a --timeout-ms past it", *notBeforeMs)
	}

	conn, err := browser.Connect(resolveCDPAddr(*addrFlag, *sightmapDirFlag), *tabFlag)
	if err != nil {
		return err
	}
	defer conn.Close()

	read := func() (*pageState, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return readState(ctx, conn, *sightmapDirFlag, q, nil)
	}
	if *forMs > 0 {
		return expectThroughout(read, conds, time.Duration(*forMs)*time.Millisecond, 100*time.Millisecond)
	}
	start := time.Now()
	deadline := start.Add(time.Duration(*timeoutMs) * time.Millisecond)
	var last *pageState
	var lastErr error
	for {
		st, err := read()
		if err == nil {
			last, lastErr = st, nil
			if allHold(conds, st) && *notBeforeMs > 0 && time.Since(start) < time.Duration(*notBeforeMs)*time.Millisecond {
				return fmt.Errorf("expect: %s held after %dms, before %dms", describe(conds), time.Since(start).Milliseconds(), *notBeforeMs)
			}
			if allHold(conds, st) {
				// The matches, when there are a few: a check that holds needs no list.
				if len(st.Nodes) <= 3 {
					for _, n := range st.Nodes {
						printJSONLine(project(n, nil))
					}
				}
				fmt.Fprintf(os.Stderr, "ok: %s\n", describe(conds))
				return nil
			}
		} else {
			lastErr = err
		}
		if time.Now().After(deadline) {
			break
		}
		time.Sleep(150 * time.Millisecond)
	}
	if last == nil {
		return fmt.Errorf("expect: timed out after %dms: %v", *timeoutMs, lastErr)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "expect: timed out after %dms", *timeoutMs)
	for _, c := range conds {
		if !c.ok(last) {
			fmt.Fprintf(&b, "\n  want %s; saw %s", c.desc, c.observed(last))
		}
	}
	if q != nil && len(last.Nodes) == 0 {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		b.WriteString(nearMiss(ctx, conn, *sightmapDirFlag, q))
		cancel()
	}
	return errors.New(b.String())
}

// expectThroughout checks that every condition holds now and on every sample
// until d has passed: a state that must not change yet (still unread, the row
// stays). It fails at the first sample that breaks, saying when.
func expectThroughout(read func() (*pageState, error), conds []condition, d, every time.Duration) error {
	start := time.Now()
	samples := 0
	var lastErr error
	for {
		st, err := read()
		if err != nil {
			// One failed read (the tab mid-navigation) is noise, as in the wait
			// loop: keep sampling, and fail only if no read ever succeeded.
			lastErr = err
			if time.Since(start) >= d {
				if samples == 0 {
					return fmt.Errorf("expect: %v", lastErr)
				}
				fmt.Fprintf(os.Stderr, "ok: %s for %dms (%d samples)\n", describe(conds), d.Milliseconds(), samples)
				return nil
			}
			time.Sleep(every)
			continue
		}
		samples++
		for _, c := range conds {
			if !c.ok(st) {
				return fmt.Errorf("expect: %s stopped holding after %dms of %dms\n  want %s; saw %s",
					describe(conds), time.Since(start).Milliseconds(), d.Milliseconds(), c.desc, c.observed(st))
			}
		}
		if time.Since(start) >= d {
			fmt.Fprintf(os.Stderr, "ok: %s for %dms (%d samples)\n", describe(conds), d.Milliseconds(), samples)
			return nil
		}
		time.Sleep(every)
	}
}

func allHold(conds []condition, st *pageState) bool {
	for _, c := range conds {
		if !c.ok(st) {
			return false
		}
	}
	return true
}

func describe(conds []condition) string {
	parts := make([]string, len(conds))
	for i, c := range conds {
		parts[i] = c.desc
	}
	return strings.Join(parts, ", ")
}

func countCondition(qs, spec string) (condition, error) {
	op, n, err := parseCountSpec(spec)
	if err != nil {
		return condition{}, fmt.Errorf("expect: --count wants N, >=N or <=N, got %q", spec)
	}
	return condition{
		desc:     fmt.Sprintf("%s count %s%d", qs, strings.TrimPrefix(op, "="), n),
		ok:       func(st *pageState) bool { return countHolds(op, n, len(st.Nodes)) },
		observed: func(st *pageState) string { return fmt.Sprintf("%d match(es)", len(st.Nodes)) },
	}, nil
}

// pathMatches compares a page URL's path with want: equal, or a glob where *
// matches any run of characters. The query string and origin are ignored, since
// fixture parameters like ?latency=0 ride along on a page's URL.
func pathMatches(pageURL, want string) bool {
	path := pageURL
	if i := strings.Index(path, "://"); i >= 0 {
		if j := strings.IndexByte(path[i+3:], '/'); j >= 0 {
			path = path[i+3+j:]
		} else {
			path = "/"
		}
	}
	if i := strings.IndexAny(path, "?#"); i >= 0 {
		path = path[:i]
	}
	if !strings.Contains(want, "*") {
		return path == want
	}
	return globMatch(want, path)
}

func globMatch(pattern, s string) bool {
	// Iterative wildcard matching with one backtrack point: on a mismatch after a
	// *, retry with the * taking one more character. Linear in practice, and right
	// for any number of stars (a first-occurrence scan is not: *aa*aa*b vs abaaab).
	p, i, star, mark := 0, 0, -1, 0
	for i < len(s) {
		switch {
		case p < len(pattern) && pattern[p] == '*':
			star, mark = p, i
			p++
		case p < len(pattern) && pattern[p] == s[i]:
			p++
			i++
		case star >= 0:
			p, mark = star+1, mark+1
			i = mark
		default:
			return false
		}
	}
	for p < len(pattern) && pattern[p] == '*' {
		p++
	}
	return p == len(pattern)
}
