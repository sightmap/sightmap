// Request assertions: `expect --request 'PATCH /api/issues/*'` asks what the page
// sent, answered from the daemon's network collector, so a check such as "one
// write per edit" or "no request when the value did not change" needs no eval of
// the network log. The collector's buffers are not cleared on navigation, so a
// check names the boundary it means with --since.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/sightmap/sightmap/go/sightmap"
)

// stepStart is when the most recent action step of the running `run` script began
// (zero outside a script). `--since step` counts requests from then, so an
// `expect --request` right after a `fill` sees what the fill sent.
var stepStart time.Time

// runStart is when the running `run` script began (zero outside a script):
// `--since run` is the whole script so far, for "no console errors from here to
// the end".
var runStart time.Time

// actionSteps are the run steps that act on the page, and so start a new
// `--since step` window. Reads (get, expect, eval, wait-for, screenshot) do not.
var actionSteps = map[string]bool{
	"navigate": true, "back": true, "forward": true, "click": true, "fill": true, "hover": true, "focus": true, "blur": true, "keypress": true,
	"keys": true, "scroll": true, "drag": true, "dialog": true,
}

// sinceHelp describes --since for the commands that take it.
const sinceHelp = "With --request or --console, only those since: navigate (the tab's last page load, the default), step (the last action step of a run script), run (the start of the run script) or start (this command)"

// sinceQuery turns a --since value into the daemon query parameters that bound a
// network read. `navigate` is the page load of each request's tab (SPA route
// changes with pushState do not start a new one). The boundary is fixed when
// this is called, so a wait that polls keeps asking about the same window.
func sinceQuery(since string) (url.Values, error) {
	q := url.Values{}
	switch since {
	case "", "navigate":
		q.Set("since", "navigate")
	case "step":
		if stepStart.IsZero() {
			return nil, errors.New("--since step needs a `run` script: it is the window since the last action step began (use navigate or start here)")
		}
		q.Set("since_ts", strconv.FormatInt(stepStart.UnixMilli(), 10))
	case "run":
		if runStart.IsZero() {
			return nil, errors.New("--since run needs a `run` script (use navigate or start here)")
		}
		q.Set("since_ts", strconv.FormatInt(runStart.UnixMilli(), 10))
	case "start":
		q.Set("since_ts", strconv.FormatInt(time.Now().UnixMilli(), 10))
	default:
		return nil, fmt.Errorf("--since wants navigate, step, run or start, got %q", since)
	}
	return q, nil
}

// requestWindow is the network read an expect polls: the bounded query and, when
// a body is checked, a body-fetching fallback.
type requestWindow struct {
	sightmapDir string
	query       url.Values
	needBodies  bool
}

// windowRead is one read of the window: its requests, oldest first, and how many
// entries the daemon's rings had dropped.
type windowRead struct {
	Requests []sightmap.Request
	// Dropped counts every entry the rings read had dropped from their fronts,
	// whatever window they belonged to: it says the buffer has overflowed.
	Dropped int
	// DroppedInWindow counts the dropped entries that were inside this window. When
	// it is not 0 the window lost requests, and a count over what is left is a
	// floor.
	DroppedInWindow int
}

// fetch returns the window's requests, oldest first, and what the daemon's
// buffers had dropped. A preflight is not the app's request and is left out. The
// read includes successful static requests (static=1), so an assertion about
// what the page sent sees a script or an image it loaded, and the static ring's
// drops are counted with the main ring's.
func (w requestWindow) fetch() (windowRead, error) {
	body, err := devtoolsGet(w.sightmapDir, "/devtools/network", w.query)
	if err != nil {
		return windowRead{}, err
	}
	var res networkResult
	if err := json.Unmarshal(body, &res); err != nil {
		return windowRead{}, fmt.Errorf("parse network response: %w", err)
	}
	out := make([]sightmap.Request, 0, len(res.Entries))
	for _, e := range res.Entries {
		if strings.EqualFold(e.ResourceType, "Preflight") {
			continue
		}
		r := e.Request
		if w.needBodies && r.ReqBody == nil && r.Method != "GET" && r.Method != "HEAD" {
			// Chrome leaves a large or blob body out of the request event; ask for it.
			if b, err := devtoolsGet(w.sightmapDir, "/devtools/network/body", url.Values{"index": {strconv.Itoa(r.Index)}, "kind": {"request"}}); err == nil && len(b) > 0 {
				r.ReqBody = &sightmap.Body{Content: string(b), Size: len(b)}
			}
		}
		out = append(out, r)
	}
	return windowRead{Requests: out, Dropped: res.Dropped + res.DroppedStatic, DroppedInWindow: res.DroppedInWindow}, nil
}

// parseRequestSpec splits 'PATCH /api/issues/*' into a method and a URL
// pattern. Either may be missing: a lone word of capitals is a method, anything
// else a pattern.
func parseRequestSpec(spec string) (method, pattern string, err error) {
	f := strings.Fields(spec)
	switch {
	case len(f) == 2:
		method, pattern = strings.ToUpper(f[0]), f[1]
	case len(f) == 1 && isMethodWord(f[0]):
		method = strings.ToUpper(f[0])
	case len(f) == 1:
		pattern = f[0]
	default:
		return "", "", fmt.Errorf("expect: --request wants 'METHOD /path/*', got %q", spec)
	}
	if method == "*" {
		method = ""
	}
	return method, pattern, nil
}

func isMethodWord(s string) bool {
	if s == "*" {
		return true
	}
	for _, c := range s {
		if c < 'A' || c > 'Z' {
			return false
		}
	}
	return s != ""
}

// requestURLMatches compares a request's URL with a pattern, where * matches any
// run of characters: a path (`/api/issues/*`, the query ignored, as for --url),
// a path with a query (`/api/search?q=*`), or a full URL.
func requestURLMatches(rawURL, pattern string) bool {
	switch {
	case pattern == "":
		return true
	case strings.Contains(pattern, "://"):
		return globMatch(pattern, rawURL)
	case strings.Contains(pattern, "?"):
		u, err := url.Parse(rawURL)
		return err == nil && globMatch(pattern, u.RequestURI())
	}
	return pathMatches(rawURL, pattern)
}

// bodyCheck is one --body-has: a JSON path (or form field) that must equal a
// value, or merely be present when no value is given.
type bodyCheck struct {
	path, want string
	hasWant    bool
}

func parseBodyCheck(spec string) (bodyCheck, error) {
	path, want, has := strings.Cut(spec, "=")
	if path == "" {
		return bodyCheck{}, fmt.Errorf("expect: --body-has wants KEY=VALUE (or KEY for present), got %q", spec)
	}
	return bodyCheck{path: path, want: want, hasWant: has}, nil
}

func (c bodyCheck) String() string {
	if !c.hasWant {
		return c.path
	}
	return c.path + "=" + c.want
}

// bodyHolds reports whether a request's body satisfies every check. A body is
// read as JSON (the check's key is a dotted path, `issue.status`; a number or
// boolean compares as written) or, failing that, as a form
// (`application/x-www-form-urlencoded`), whose fields are the keys.
func bodyHolds(b *sightmap.Body, checks []bodyCheck) bool {
	if len(checks) == 0 {
		return true
	}
	if b == nil {
		return false
	}
	var form url.Values
	if !json.Valid([]byte(b.Content)) {
		form, _ = url.ParseQuery(b.Content)
	}
	for _, c := range checks {
		var got string
		var ok bool
		if form != nil {
			vs, has := form[c.path]
			if has && len(vs) > 0 {
				got, ok = vs[0], true
			}
		} else if !c.hasWant {
			// Presence: a key whose value is JSON null is present, though JSONPath,
			// which reads a value, finds nothing there.
			if !sightmap.JSONPathPresent(b.Content, c.path) {
				return false
			}
			continue
		} else {
			got, ok = sightmap.JSONPath(b.Content, c.path)
		}
		if !ok || (c.hasWant && got != c.want) {
			return false
		}
	}
	return true
}

// requestCondition builds the condition for `--request SPEC [--body-has ...]
// [--count N]`: the number of requests in the window matching the method, URL
// pattern and body checks satisfies the count (at least one, by default).
func requestCondition(spec string, bodyHas []string, count, since string) (condition, error) {
	method, pattern, err := parseRequestSpec(spec)
	if err != nil {
		return condition{}, err
	}
	var checks []bodyCheck
	for _, s := range bodyHas {
		c, err := parseBodyCheck(s)
		if err != nil {
			return condition{}, err
		}
		checks = append(checks, c)
	}
	op, n, err := countOrDefault(count)
	if err != nil {
		return condition{}, fmt.Errorf("expect: --count with --request wants N, >=N or <=N, got %q", count)
	}
	if since == "" {
		since = "navigate"
	}

	desc := "requests"
	if method != "" || pattern != "" {
		desc = strings.TrimSpace(method + " " + pattern)
	}
	for _, c := range checks {
		desc += " with " + c.String()
	}
	var wantDesc string
	switch {
	case op == ">=" && n == 1:
		wantDesc = "a request " + desc
	case op == "=" && n == 0:
		wantDesc = "no request " + desc
	default:
		wantDesc = fmt.Sprintf("%s%d requests %s", strings.TrimPrefix(op, "="), n, desc)
	}
	wantDesc += " since " + since

	// split puts the window's requests into those the method and URL select and
	// those that also have the body.
	split := func(st *pageState) (byRoute, matching []sightmap.Request) {
		for _, r := range st.Requests {
			if (method != "" && !strings.EqualFold(r.Method, method)) || !requestURLMatches(r.URL, pattern) {
				continue
			}
			byRoute = append(byRoute, r)
			if bodyHolds(r.ReqBody, checks) {
				matching = append(matching, r)
			}
		}
		return byRoute, matching
	}
	return condition{
		desc: wantDesc,
		ok: func(st *pageState) bool {
			_, matching := split(st)
			return countHoldsOverWindow(op, n, len(matching), st.RequestsLost)
		},
		observed: func(st *pageState) string {
			byRoute, matching := split(st)
			s := fmt.Sprintf("%d matching", len(matching))
			if len(checks) > 0 {
				s += fmt.Sprintf(" (%d by method and URL, %d with that body)", len(byRoute), len(matching))
			}
			if inconclusive(op, n, len(matching), st.RequestsLost) {
				s += fmt.Sprintf(", inconclusive: the buffer dropped %d requests from the window, so more may have matched", st.RequestsLost)
			}
			s += "; " + listRequests(st.Requests, st.RequestsDropped)
			return s
		},
	}, nil
}

// listRequests names the requests in a window, newest last, for a failed
// expectation to show what the page did send. dropped is how many entries the
// buffers had dropped, in or out of the window.
func listRequests(rs []sightmap.Request, dropped int) string {
	var s string
	if len(rs) == 0 {
		s = "no requests in the window"
	} else {
		shown := rs
		if len(shown) > 6 {
			shown = shown[len(shown)-6:]
		}
		parts := make([]string, len(shown))
		for i, r := range shown {
			p := r.URL
			if u, err := url.Parse(r.URL); err == nil {
				p = u.RequestURI()
			}
			parts[i] = r.Method + " " + clip(p, 60)
		}
		s = "requests in the window: " + strings.Join(parts, ", ")
		if len(rs) > len(shown) {
			s += fmt.Sprintf(" (and %d earlier)", len(rs)-len(shown))
		}
	}
	if dropped > 0 {
		s += fmt.Sprintf(" [%d earlier entries had already left the buffer]", dropped)
	}
	return s
}

// parseCountSpec reads N, >=N or <=N.
func parseCountSpec(spec string) (op string, n int, err error) {
	op, num := "=", spec
	switch {
	case strings.HasPrefix(spec, ">="):
		op, num = ">=", spec[2:]
	case strings.HasPrefix(spec, "<="):
		op, num = "<=", spec[2:]
	}
	n, err = strconv.Atoi(strings.TrimSpace(num))
	return op, n, err
}

// countHoldsOverWindow is countHolds over a window that may have lost entries to
// the ring buffer. What it kept is a floor on the true count, so a condition
// that is met by the entries left (>=N reached) still holds, and one that only
// fails on more matches (an exact count, <=N, none at all) does not: it is
// inconclusive. See inconclusive.
func countHoldsOverWindow(op string, want, got, lost int) bool {
	return countHolds(op, want, got) && !inconclusive(op, want, got, lost)
}

// inconclusive reports whether a count condition that the retained entries
// satisfy cannot be trusted, because the window lost entries: it holds for the
// count seen, but would not for a larger one. >=N never is, since the entries
// left already prove it.
func inconclusive(op string, want, got, lost int) bool {
	return lost > 0 && op != ">=" && countHolds(op, want, got)
}

// countOrDefault reads --count for an event check: at least one when absent.
func countOrDefault(spec string) (op string, n int, err error) {
	if spec == "" {
		return ">=", 1, nil
	}
	return parseCountSpec(spec)
}

func countHolds(op string, want, got int) bool {
	switch op {
	case ">=":
		return got >= want
	case "<=":
		return got <= want
	}
	return got == want
}
