package main

import (
	"testing"

	"github.com/sightmap/sightmap/go/browser"
)

// `intercept list` and the add confirmation show the skip beside the times.
func TestDescribeRuleSkip(t *testing.T) {
	rule := func(skip, skipLeft, times, left int) browser.InterceptRule {
		return browser.InterceptRule{
			Routes: []string{"POST /api/todos"}, Status: 503,
			Skip: skip, SkipLeft: skipLeft, Times: times, Left: left,
		}
	}
	for _, tc := range []struct {
		name string
		r    browser.InterceptRule
		want string
	}{
		{"neither", rule(0, 0, 0, 0), "POST /api/todos: answer 503"},
		{"skip only", rule(1, 1, 0, 0), "POST /api/todos: answer 503, skip 1 (1 left)"},
		{"skip spent", rule(1, 0, 0, 0), "POST /api/todos: answer 503, skip 1 (0 left)"},
		{"skip and times", rule(2, 1, 3, 3), "POST /api/todos: answer 503, skip 2 (1 left), times 3 (3 left)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := describeRule(tc.r); got != tc.want {
				t.Errorf("describeRule = %q, want %q", got, tc.want)
			}
		})
	}
}
