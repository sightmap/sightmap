// Console assertions: `expect --console error [--console-text S] [--count N]`
// asks what the page logged, from the daemon's console collector, so "no console
// errors while this renders" or "exactly one warning" needs no eval that hooks
// console in the page. The window is the same as for --request.
package main

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"github.com/sightmap/sightmap/go/sightmap"
)

// consoleWindow is the console read an expect polls.
type consoleWindow struct {
	sightmapDir string
	query       url.Values
}

// consoleLevels are the levels --console takes. `error` means what a failing
// page logs: console.error calls and uncaught exceptions. `any` is every level.
var consoleLevels = []string{"error", "warn", "log", "info", "debug", "any"}

// consoleQuery adds the level to the window's query: error is console errors and
// uncaught exceptions together, any is unfiltered, the rest are exact.
func consoleQuery(window url.Values, level string) (url.Values, error) {
	q := url.Values{}
	for k, v := range window {
		q[k] = v
	}
	switch level {
	case "error":
		q.Set("errors", "1")
	case "any":
	case "warn", "log", "info", "debug":
		q.Set("level", level)
	default:
		return nil, fmt.Errorf("expect: --console wants one of %s, got %q", strings.Join(consoleLevels, ", "), level)
	}
	return q, nil
}

// consoleRead is one read of the console window: its messages, oldest first, and
// what the ring had dropped.
type consoleRead struct {
	Messages []sightmap.Message
	// Dropped counts every message the ring had dropped, whatever window it
	// belonged to; DroppedInWindow only those inside this one, at a level the query
	// could have matched. When that is not 0 the window lost messages, and a count
	// over what is left is a floor.
	Dropped         int
	DroppedInWindow int
}

func (w consoleWindow) fetch() (consoleRead, error) {
	body, err := devtoolsGet(w.sightmapDir, "/devtools/console", w.query)
	if err != nil {
		return consoleRead{}, err
	}
	var res consoleResult
	if err := json.Unmarshal(body, &res); err != nil {
		return consoleRead{}, fmt.Errorf("parse console response: %w", err)
	}
	out := make([]sightmap.Message, len(res.Entries))
	for i, e := range res.Entries {
		out[i] = e.Message
	}
	return consoleRead{Messages: out, Dropped: res.Dropped, DroppedInWindow: res.DroppedInWindow}, nil
}

// consoleCondition builds the condition for `--console LEVEL [--console-text S]
// [--count N]`: the number of messages in the window at that level, containing
// every given text, satisfies the count (at least one, by default). A count over
// a window the ring buffer dropped messages from is a floor: what only fails on
// more matches (none, an exact count, at most N) is inconclusive and does not
// pass, the same rule as for requests.
func consoleCondition(level string, texts []string, count, since string) (condition, error) {
	op, n, err := countOrDefault(count)
	if err != nil {
		return condition{}, fmt.Errorf("expect: --count with --console wants N, >=N or <=N, got %q", count)
	}
	if since == "" {
		since = "navigate"
	}
	// The noun first, then what it contains: "console error messages containing
	// "x"", "console messages" for any level.
	noun := "console " + level + " messages"
	if level == "any" {
		noun = "console messages"
	}
	suffix := ""
	for i, t := range texts {
		if i == 0 {
			suffix += " containing "
		} else {
			suffix += " and "
		}
		suffix += fmt.Sprintf("%q", t)
	}
	var want string
	switch {
	case op == ">=" && n == 1:
		want = "a " + strings.TrimSuffix(noun, "s") + suffix
	case op == "=" && n == 0:
		want = "no " + noun + suffix
	default:
		want = fmt.Sprintf("%s%d %s%s", strings.TrimPrefix(op, "="), n, noun, suffix)
	}
	want += " since " + since

	matching := func(st *pageState) []sightmap.Message {
		var out []sightmap.Message
		for _, m := range st.Console {
			ok := true
			for _, t := range texts {
				ok = ok && strings.Contains(m.Text, t)
			}
			if ok {
				out = append(out, m)
			}
		}
		return out
	}
	return condition{
		desc: want,
		ok: func(st *pageState) bool {
			return countHoldsOverWindow(op, n, len(matching(st)), st.ConsoleLost)
		},
		observed: func(st *pageState) string {
			ms := matching(st)
			s := fmt.Sprintf("%d matching", len(ms))
			if len(ms) > 0 {
				s += ": " + listConsole(ms)
			} else if len(st.Console) > 0 {
				s += fmt.Sprintf(" (%d other messages in the window: %s)", len(st.Console), listConsole(st.Console))
			}
			if inconclusive(op, n, len(ms), st.ConsoleLost) {
				s += fmt.Sprintf(", inconclusive: the buffer dropped %d messages from the window, so more may have matched", st.ConsoleLost)
			}
			if st.ConsoleDropped > 0 {
				s += fmt.Sprintf(" [%d earlier entries had already left the buffer]", st.ConsoleDropped)
			}
			return s
		},
	}, nil
}

// listConsole names up to three messages, each cut short.
func listConsole(ms []sightmap.Message) string {
	shown := ms
	if len(shown) > 3 {
		shown = shown[len(shown)-3:]
	}
	parts := make([]string, len(shown))
	for i, m := range shown {
		parts[i] = fmt.Sprintf("%s %q", m.Level, clip(strings.Join(strings.Fields(m.Text), " "), 100))
	}
	s := strings.Join(parts, "; ")
	if len(ms) > len(shown) {
		s += fmt.Sprintf("; and %d earlier", len(ms)-len(shown))
	}
	return s
}
