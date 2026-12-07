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

func (w consoleWindow) fetch() ([]sightmap.Message, int, error) {
	body, err := devtoolsGet(w.sightmapDir, "/devtools/console", w.query)
	if err != nil {
		return nil, 0, err
	}
	var res consoleResult
	if err := json.Unmarshal(body, &res); err != nil {
		return nil, 0, fmt.Errorf("parse console response: %w", err)
	}
	out := make([]sightmap.Message, len(res.Entries))
	for i, e := range res.Entries {
		out[i] = e.Message
	}
	return out, res.Dropped, nil
}

// consoleCondition builds the condition for `--console LEVEL [--console-text S]
// [--count N]`: the number of messages in the window at that level, containing
// every given text, satisfies the count (at least one, by default).
func consoleCondition(level string, texts []string, count, since string) (condition, error) {
	op, n, err := countOrDefault(count)
	if err != nil {
		return condition{}, fmt.Errorf("expect: --count with --console wants N, >=N or <=N, got %q", count)
	}
	if since == "" {
		since = "navigate"
	}
	what := "console " + level
	if level == "any" {
		what = "console message"
	}
	for _, t := range texts {
		what += fmt.Sprintf(" containing %q", t)
	}
	var want string
	switch {
	case op == ">=" && n == 1:
		want = "a " + what
	case op == "=" && n == 0:
		want = "no " + what
	default:
		want = fmt.Sprintf("%s%d %s messages", strings.TrimPrefix(op, "="), n, strings.TrimPrefix(what, "console "))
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
		ok:   func(st *pageState) bool { return countHolds(op, n, len(matching(st))) },
		observed: func(st *pageState) string {
			ms := matching(st)
			s := fmt.Sprintf("%d matching", len(ms))
			if len(ms) > 0 {
				s += ": " + listConsole(ms)
			} else if len(st.Console) > 0 {
				s += fmt.Sprintf(" (%d other %s in the window: %s)", len(st.Console), level, listConsole(st.Console))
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
