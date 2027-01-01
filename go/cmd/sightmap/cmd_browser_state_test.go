package main

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/sightmap/sightmap/go/compquery"
	"github.com/sightmap/sightmap/go/sightmap"
)

func TestPathMatches(t *testing.T) {
	cases := []struct {
		url, want string
		ok        bool
	}{
		{"http://localhost:5173/inbox?latency=0", "/inbox", true},
		{"http://localhost:5173/inbox/WEB-144", "/inbox", false},
		{"http://localhost:5173/team/WEB/triage/WEB-153#x", "/team/WEB/triage/*", true},
		{"http://localhost:5173/team/WEB/triage", "/team/*/triage/*", false},
		{"http://localhost:5173", "/", true},
		{"http://localhost:5173/view/v1", "/view/*", true},
		{"http://localhost:5173/a/b/c", "/a/*/c", true},
		// Three or more stars need backtracking: the first "aa" is not the one to take.
		{"http://x/abaaab", "/*aa*aa*b", false},
		{"http://x/abaaaab", "/*aa*aa*b", true},
		{"http://x/team/WEB/cycles/14/x", "/team/*/cycles/*/*", true},
		{"http://x/team/WEB/cycles", "/team/*/cycles/*/*", false},
		{"http://x/inbox", "/inbox*", true},
		{"http://x/", "/*", true},
	}
	for _, c := range cases {
		if got := pathMatches(c.url, c.want); got != c.ok {
			t.Errorf("pathMatches(%q, %q) = %v, want %v", c.url, c.want, got, c.ok)
		}
	}
}

func TestExpectThroughout(t *testing.T) {
	// "InboxRow[unread=true]" holds while some row reads unread=true: the state is a
	// sample's matches, and the condition is that there are some.
	cond := condition{
		desc:     "InboxRow[unread=true] present",
		ok:       func(st *pageState) bool { return len(st.Nodes) > 0 },
		observed: func(st *pageState) string { return "0 matches" },
	}
	state := func(unread string) *pageState {
		if unread != "true" {
			return &pageState{}
		}
		return &pageState{Nodes: []componentState{{Props: map[string]string{"unread": unread}}}}
	}
	n := 0
	steady := func() (*pageState, error) { n++; return state("true"), nil }
	if err := expectThroughout(steady, []condition{cond}, 30*time.Millisecond, 5*time.Millisecond); err != nil {
		t.Fatalf("steady state: %v", err)
	}
	if n < 3 {
		t.Errorf("sampled %d times over 30ms, want several", n)
	}
	n = 0
	flips := func() (*pageState, error) {
		n++
		if n >= 3 {
			return state("false"), nil
		}
		return state("true"), nil
	}
	err := expectThroughout(flips, []condition{cond}, time.Second, 5*time.Millisecond)
	if err == nil || !strings.Contains(err.Error(), "stopped holding") || !strings.Contains(err.Error(), `saw 0 matches`) {
		t.Errorf("a state that changes: err = %v", err)
	}
	// A failed read in between is noise, not a failure.
	n = 0
	flaky := func() (*pageState, error) {
		n++
		if n == 2 {
			return nil, errors.New("tab navigating")
		}
		return state("true"), nil
	}
	if err := expectThroughout(flaky, []condition{cond}, 30*time.Millisecond, 5*time.Millisecond); err != nil {
		t.Errorf("one failed read: %v", err)
	}
	// No read ever succeeding is a failure.
	broken := func() (*pageState, error) { return nil, errors.New("gone") }
	if err := expectThroughout(broken, []condition{cond}, 20*time.Millisecond, 5*time.Millisecond); err == nil {
		t.Error("no successful read: want an error")
	}
}

func TestCorpusPropertyShadowsBuiltin(t *testing.T) {
	n := componentState{Props: map[string]string{"focused": ""}, Focused: false}
	if v, _ := field(n, "focused"); v != "" {
		t.Errorf("field focused = %q, want the corpus value \"\"", v)
	}
	if v, _ := field(componentState{Focused: true}, "focused"); v != "true" {
		t.Errorf("built-in focused = %q, want true", v)
	}
	if _, ok := project(n, nil)["focused"]; !ok {
		t.Error("project dropped the corpus focused property")
	}
}

func TestCountCondition(t *testing.T) {
	st := &pageState{Nodes: make([]componentState, 3)}
	for spec, want := range map[string]bool{"3": true, "2": false, ">=2": true, ">=4": false, "<=3": true, "<=2": false} {
		c, err := countCondition("Row", spec)
		if err != nil {
			t.Fatalf("%s: %v", spec, err)
		}
		if got := c.ok(st); got != want {
			t.Errorf("count %s with 3 matches: %v, want %v", spec, got, want)
		}
	}
	if _, err := countCondition("Row", "many"); err == nil {
		t.Error("countCondition accepted a non-number")
	}
}

func TestKeySteps(t *testing.T) {
	k := func(s string) keyStep { return keyStep{text: s} }
	ty := func(s string) keyStep { return keyStep{text: s, typed: true} }
	cases := []struct {
		args, keys []string
		want       []keyStep
	}{
		{[]string{"g", "m"}, []string{"g", "m"}, []keyStep{k("g"), k("m")}},
		{[]string{"Meta+k", "--type", "prio", "Enter"}, []string{"Meta+k", "Enter"}, []keyStep{k("Meta+k"), ty("prio"), k("Enter")}},
		// Two --type flags in one call; the second must not swallow the first.
		{[]string{"f", "--type", "Labels", "Enter", "--type", "Bug", "Enter"}, []string{"f", "Enter", "Enter"},
			[]keyStep{k("f"), ty("Labels"), k("Enter"), ty("Bug"), k("Enter")}},
		{[]string{"--type=hi", "Meta+Enter"}, []string{"Meta+Enter"}, []keyStep{ty("hi"), k("Meta+Enter")}},
		{[]string{"--focus", "Composer", "--type", "x", "--settle", "Enter"}, []string{"Enter"}, []keyStep{ty("x"), k("Enter")}},
		{[]string{"--delay-ms", "80", "j", "--sightmap-dir", "d", "s"}, []string{"j", "s"}, []keyStep{k("j"), k("s")}},
		// --human is a bool flag: it must not swallow the key after it, which would put that key
		// after the typed text. --seed takes a value.
		{[]string{"--human", "a", "--type", "x", "b"}, []string{"a", "b"}, []keyStep{k("a"), ty("x"), k("b")}},
		{[]string{"--human", "--seed", "7", "a", "--type", "x", "b"}, []string{"a", "b"}, []keyStep{k("a"), ty("x"), k("b")}},
	}
	for _, c := range cases {
		if got := keySteps(c.args, c.keys); !reflect.DeepEqual(got, c.want) {
			t.Errorf("keySteps(%q) = %v, want %v", c.args, got, c.want)
		}
	}
}

func TestEvalHint(t *testing.T) {
	cases := map[string]string{
		`document.querySelector("[data-component=IssueRow]").dataset.group`:            "browser get",
		`[...document.querySelectorAll("[data-component=Toast]")].map(e=>e.innerText)`: "browser get",
		`new Promise(r => setTimeout(r, 500))`:                                         "browser expect",
		`document.querySelector("[data-action=apply]").click()`:                        "browser click",
		`getComputedStyle(document.querySelector(".x")).color`:                         "style:color",
		`localStorage.getItem("app.draft")`:                                            "browser storage get",
		`location.pathname`:                                                            "",
	}
	for script, want := range cases {
		got := evalHint(script)
		if want == "" && got != "" || want != "" && !strings.Contains(got, want) {
			t.Errorf("evalHint(%q) = %q, want it to mention %q", script, got, want)
		}
	}
}

func TestTakeSettle(t *testing.T) {
	s, rest := takeSettle([]string{"http://x/", "--settle", "--sightmap-dir", "d"})
	if !s || !reflect.DeepEqual(rest, []string{"http://x/", "--sightmap-dir", "d"}) {
		t.Errorf("takeSettle = %v, %q", s, rest)
	}
	if s, _ := takeSettle([]string{"http://x/"}); s {
		t.Error("takeSettle found a --settle that wasn't there")
	}
	// The flag package's other forms of a bool flag, before or after the URL.
	for _, c := range []struct {
		args []string
		want bool
	}{
		{[]string{"http://x/", "--settle=true"}, true},
		{[]string{"--settle=true", "http://x/"}, true},
		{[]string{"-settle=1", "http://x/"}, true},
		{[]string{"http://x/", "--settle=false"}, false},
		{[]string{"--settle", "http://x/", "--settle=false"}, false},
	} {
		s, rest := takeSettle(c.args)
		if s != c.want || !reflect.DeepEqual(rest, []string{"http://x/"}) {
			t.Errorf("takeSettle(%q) = %v, %q; want %v, [http://x/]", c.args, s, rest, c.want)
		}
	}
	// Not the flag: a URL or value that merely contains the word.
	if s, rest := takeSettle([]string{"http://x/settle", "--settled"}); s || len(rest) != 2 {
		t.Errorf("takeSettle matched a non-flag: %v %q", s, rest)
	}
}

func TestProject(t *testing.T) {
	n := componentState{Component: "IssueRow", Props: map[string]string{"identifier": "WEB-1", "group": "g"}, Text: "t", Visible: true}
	if got := project(n, []string{"identifier", "visible", "nope"}); !reflect.DeepEqual(got, map[string]any{"identifier": "WEB-1", "visible": "true", "nope": nil}) {
		t.Errorf("project with fields = %v", got)
	}
	if got := project(n, nil); !reflect.DeepEqual(got, map[string]any{"component": "IssueRow", "identifier": "WEB-1", "group": "g", "text": "t"}) {
		t.Errorf("project without fields = %v", got)
	}
}

// What is typed into a control a corpus marks `privacy: block` or `mask` stays
// out of every state command's output: extraction.state clears Value, so
// `value` reads as absent (a corpus property of that name still wins).
func TestStateClearsValueOfPrivateComponents(t *testing.T) {
	for _, tc := range []struct {
		privacy   string
		wantValue string
	}{
		{"", "hunter2"},
		{"unmask", "hunter2"},
		{"block", ""},
		{"mask", ""},
	} {
		t.Run("privacy="+tc.privacy, func(t *testing.T) {
			node := &sightmap.ComponentNode{Id: "2", Value: "hunter2", IsVisible: true}
			root := &sightmap.ComponentNode{Id: "1", Children: []*sightmap.ComponentNode{node}}
			ex := &extraction{page: &matchedPage{
				root:    root,
				matches: map[*sightmap.ComponentNode]*sightmap.ComponentMatch{node: {Name: "Secret", Privacy: tc.privacy}},
				props:   map[string]map[string]string{},
			}}
			q, err := compquery.ParseQuery("Secret")
			if err != nil {
				t.Fatal(err)
			}
			st := ex.state(q)
			if len(st.Nodes) != 1 {
				t.Fatalf("matched %d nodes", len(st.Nodes))
			}
			if got := st.Nodes[0].Value; got != tc.wantValue {
				t.Fatalf("Value = %q, want %q", got, tc.wantValue)
			}
			got, ok := field(st.Nodes[0], "value")
			if tc.wantValue == "" && (ok && got != "") {
				t.Fatalf("field value = %q, %v: want it absent", got, ok)
			}
			if tc.wantValue != "" && got != tc.wantValue {
				t.Fatalf("field value = %q, want %q", got, tc.wantValue)
			}
			if row := watchRow(st.Nodes[0], []string{"value"}); row["value"] != tc.wantValue {
				t.Fatalf("watch row = %v, want value %q", row, tc.wantValue)
			}
		})
	}
}
