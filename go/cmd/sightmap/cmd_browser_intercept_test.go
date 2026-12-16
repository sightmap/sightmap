package main

import (
	"strings"
	"testing"

	"github.com/sightmap/sightmap/go/browser"
)

// `intercept list` and the add confirmation show the skip beside the times.
func TestDescribeRuleSkip(t *testing.T) {
	base := browser.InterceptRule{Routes: []string{"POST /api/todos"}, Status: 503}
	for _, tc := range []struct {
		name string
		r    browser.InterceptRule
		want string
	}{
		{"neither", base, "POST /api/todos: answer 503"},
		{"skip only", withCounts(base, 1, 1, 0, 0), "answer 503, skip 1 (1 left)"},
		{"skip spent", withCounts(base, 1, 0, 0, 0), "answer 503, skip 1 (0 left)"},
		{"skip and times", withCounts(base, 2, 1, 3, 3), "answer 503, skip 2 (1 left), times 3 (3 left)"},
	} {
		if got := describeRule(tc.r); !strings.Contains(got, tc.want) || (tc.name != "neither" && !strings.HasPrefix(got, "POST /api/todos: ")) {
			t.Errorf("%s: describeRule = %q, want it to contain %q", tc.name, got, tc.want)
		}
	}
	if got := describeRule(base); strings.Contains(got, "skip") {
		t.Errorf("a rule with no skip should not mention one: %q", got)
	}
}

func withCounts(r browser.InterceptRule, skip, skipLeft, times, left int) browser.InterceptRule {
	r.Skip, r.SkipLeft, r.Times, r.Left = skip, skipLeft, times, left
	return r
}
