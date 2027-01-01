// `sightmap navigations list`: a client of the daemon's navigation log, beside
// `console` and `network`. The collector records each navigation of every tab's
// main frame (see browser.Navigation); this renders what it returns.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/url"
	"os"
	"strconv"
	"time"

	"github.com/sightmap/sightmap/go/browser"
)

// navigationsResult is the /devtools/navigations response.
type navigationsResult struct {
	Entries []browser.Navigation `json:"entries"`
	Dropped int                  `json:"dropped"`
	// DroppedInWindow counts the dropped entries that fell inside the query's own
	// window (its tab, after its cursor, since the page load it named): when it is
	// not 0 the reader lost entries between its cursor and the first it got.
	DroppedInWindow int `json:"droppedInWindow"`
}

func runNavigations(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: sightmap navigations list [flags]")
	}
	switch args[0] {
	case "list":
		return runNavigationsList(args[1:])
	default:
		return fmt.Errorf("navigations: unknown subcommand %q (want list)", args[0])
	}
}

func runNavigationsList(args []string) error {
	fs := flag.NewFlagSet("navigations list", flag.ContinueOnError)
	tab := fs.String("tab", "", "Filter by tab ID")
	after := fs.Int("after", 0, "Only entries numbered after SEQ, oldest first: pass the last seq seen to read what came since (with --limit, the first N after it)")
	since := fs.String("since", "", "Only entries since the tab's last document load (navigate)")
	limit := fs.Int("limit", 0, "Show only the most recent N entries, or with --after the first N after it (0 = all)")
	asJSON := fs.Bool("json", false, "Print the daemon's answer as one JSON object: entries (seq, tab, url, kind, sameDocument, ts in unix ms), dropped, droppedInWindow")
	sightmapDir := fs.String("sightmap-dir", ".sightmap", "Path to .sightmap/ dir (keys session lookup)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	afterSet := false
	fs.Visit(func(f *flag.Flag) { afterSet = afterSet || f.Name == "after" })
	if afterSet && *after < 0 {
		return fmt.Errorf("navigations list: --after wants a sequence number, got %d", *after)
	}
	if *since != "" && *since != "navigate" {
		return fmt.Errorf("navigations list: --since wants navigate, got %q", *since)
	}
	q := url.Values{}
	setNonEmpty(q, "tab", *tab)
	setNonEmpty(q, "since", *since)
	if afterSet {
		q.Set("after", strconv.Itoa(*after))
	}
	if *limit > 0 {
		q.Set("limit", strconv.Itoa(*limit))
	}
	body, err := devtoolsGet(*sightmapDir, "/devtools/navigations", q)
	if err != nil {
		return err
	}
	var res navigationsResult
	if err := json.Unmarshal(body, &res); err != nil {
		return fmt.Errorf("parse response: %w", err)
	}
	if *asJSON {
		return json.NewEncoder(os.Stdout).Encode(res)
	}
	printNavigationsList(os.Stdout, res)
	return nil
}

// printNavigationsList renders a `navigations list` result: one line per entry,
// `[seq] time kind url`, with the tab's id too when the entries span tabs. A
// reader that lost entries from its window (after a cursor it named, say) is
// told so, since what it has is then not the whole story.
func printNavigationsList(w io.Writer, res navigationsResult) {
	if len(res.Entries) == 0 {
		fmt.Fprintln(w, "No navigations captured.")
	}
	multiTab := false
	for _, e := range res.Entries {
		multiTab = multiTab || e.Tab != res.Entries[0].Tab
	}
	for _, e := range res.Entries {
		at := time.UnixMilli(e.Ts).Format("15:04:05.000")
		if multiTab {
			fmt.Fprintf(w, "[%d] %s %-9s [%s] %s\n", e.Seq, at, e.Kind, shortTab(e.Tab), e.URL)
		} else {
			fmt.Fprintf(w, "[%d] %s %-9s %s\n", e.Seq, at, e.Kind, e.URL)
		}
	}
	if res.DroppedInWindow > 0 {
		fmt.Fprintf(w, "(%d navigation entries in this window were dropped — buffer overflowed)\n", res.DroppedInWindow)
	} else {
		reportDropped(w, res.Dropped, "navigation")
	}
}
