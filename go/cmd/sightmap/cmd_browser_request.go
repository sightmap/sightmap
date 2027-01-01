// Helpers the network and console readers share: the --since window a read is bounded by,
// the request-path glob `network list --path` takes, and the count forms `expect --count`
// takes.
package main

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// sinceHelp describes --since for the commands that take it.
const sinceHelp = "Only those since: navigate (the tab's last page load, the default) or start (this command)"

// sinceQuery turns a --since value into the daemon query parameters that bound a
// network read. `navigate` is the page load of each request's tab (SPA route
// changes with pushState do not start a new one). The boundary is fixed when
// this is called, so a wait that polls keeps asking about the same window.
func sinceQuery(since string) (url.Values, error) {
	q := url.Values{}
	switch since {
	case "", "navigate":
		q.Set("since", "navigate")
	case "start":
		q.Set("since_ts", strconv.FormatInt(time.Now().UnixMilli(), 10))
	default:
		return nil, fmt.Errorf("--since wants navigate or start, got %q", since)
	}
	return q, nil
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

func countHolds(op string, want, got int) bool {
	switch op {
	case ">=":
		return got >= want
	case "<=":
		return got <= want
	}
	return got == want
}
