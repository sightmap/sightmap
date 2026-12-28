package main

import (
	"errors"
	"fmt"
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

func TestPropCondition(t *testing.T) {
	st := &pageState{Nodes: []componentState{
		{Component: "IssueRow", Props: map[string]string{"group": "status:done", "identifier": "WEB-120"}, Text: "Keyboard navigation"},
	}}
	cases := []struct {
		spec string
		ok   bool
	}{
		{"group=status:done", true},
		{"group=status:todo", false},
		{"group^=status:", true},
		{"group*=done", true},
		{"group!=status:todo", true},
		{"group!=status:done", false},
		// The first operator wins; a later "!=" belongs to the value.
		{"text=a!=b", false},
		{"text!=a=b", true},
		// ...and so does a later ">" or "~": these are text, not numbers.
		{"text=a > 3", false},
		{"text*=Keyboard ~ nav", false},
		{"missing=x", false},
		{"missing=", true},     // absent
		{"missing!=", false},   // not present
		{"identifier!=", true}, // present
		{"identifier=", false},
		{"text*=Keyboard", true},
		{"visible=false", true},
	}
	for _, c := range cases {
		cond, err := propCondition("IssueRow", c.spec)
		if err != nil {
			t.Fatalf("%s: %v", c.spec, err)
		}
		if got := cond.ok(st); got != c.ok {
			t.Errorf("%s: ok = %v, want %v (observed %s)", c.spec, got, c.ok, cond.observed(st))
		}
	}
	if _, err := propCondition("IssueRow", "novalue"); err == nil {
		t.Error("propCondition accepted a spec without an operator")
	}
	// No matches never satisfies a property condition.
	cond, _ := propCondition("IssueRow", "group=status:done")
	if cond.ok(&pageState{}) {
		t.Error("a property condition held with no matches")
	}
}

func TestListCondition(t *testing.T) {
	row := func(id string) componentState {
		return componentState{Component: "InboxRow", Props: map[string]string{"identifier": id}}
	}
	project := componentState{Component: "InboxRow", Props: map[string]string{"project": "plant-id-v2"}}
	st := &pageState{Nodes: []componentState{row("WEB-144"), row("WEB-130"), project, row("WEB-160")}}
	cases := []struct {
		kind listKind
		spec string
		ok   bool
	}{
		{listSeq, "identifier=WEB-144,WEB-130,WEB-160", true},
		{listSeq, "identifier=WEB-130,WEB-144,WEB-160", false},
		{listSeq, "identifier=WEB-144,WEB-130", false},
		{listSet, "identifier=WEB-160,WEB-144,WEB-130", true},
		{listSet, "identifier=WEB-160,WEB-144", false},
		{listContains, "identifier=WEB-160,WEB-144", true},
		{listContains, "identifier=WEB-160,WEB-999", false},
		{listContains, "identifier=WEB-144,WEB-144", false}, // a repeat must be there twice
		{listOrder, "identifier=WEB-144,WEB-160", true},
		{listOrder, "identifier=WEB-160,WEB-144", false},
		{listSeq, "title=", true}, // no match has a title: the empty list
		{listSeq, "identifier|project=WEB-144,WEB-130,plant-id-v2,WEB-160", true},
		{listSeq, "identifier|project=WEB-144,WEB-130,WEB-160", false},
	}
	for _, c := range cases {
		cond, err := listCondition("InboxRow", c.kind, c.spec)
		if err != nil {
			t.Fatalf("--%s %s: %v", c.kind, c.spec, err)
		}
		if got := cond.ok(st); got != c.ok {
			t.Errorf("--%s %s: ok = %v, want %v (observed %s)", c.kind, c.spec, got, c.ok, cond.observed(st))
		}
	}
	cond, _ := listCondition("InboxRow", listContains, "identifier=WEB-160,WEB-999")
	if got := cond.observed(st); !strings.Contains(got, "missing WEB-999") {
		t.Errorf("observed = %q, want it to name the missing value", got)
	}
	if _, err := listCondition("InboxRow", listContains, "identifier="); err == nil {
		t.Error("--contains with no values: want an error")
	}
	if got := splitValues(`a\,b,c`); !reflect.DeepEqual(got, []string{"a,b", "c"}) {
		t.Errorf("splitValues = %q", got)
	}
}

func TestNumericPropCondition(t *testing.T) {
	st := &pageState{Nodes: []componentState{{
		Component: "Dialog",
		Props:     map[string]string{"count": "12", "name": "x"},
		Box:       &sightmap.Bounds{X: 360, Y: 96, Width: 720, Height: 400},
	}}}
	cases := []struct {
		spec string
		ok   bool
	}{
		{"width=720~2", true},
		{"width=716~2", false},
		{"top=96~4", true},
		{"y=100~4", true},
		{"left=360~0", true},
		{"right=1080~0", true},
		{"bottom>=496", true},
		{"bottom>496", false},
		{"height<401", true},
		{"count>=10", true},
		{"count<10", false},
		{"name>=1", false}, // not a number
		{"name=x", true},   // plain equality still works
	}
	for _, c := range cases {
		cond, err := propCondition("Dialog", c.spec)
		if err != nil {
			t.Fatalf("%s: %v", c.spec, err)
		}
		if got := cond.ok(st); got != c.ok {
			t.Errorf("%s: ok = %v, want %v (observed %s)", c.spec, got, c.ok, cond.observed(st))
		}
	}
	// A "~" between non-numbers is text, not a tolerance.
	for _, spec := range []string{"width=abc~2", "title=Home ~ Work", "path=~/config"} {
		if _, err := propCondition("Dialog", spec); err != nil {
			t.Errorf("%s: %v; want a text condition", spec, err)
		}
	}
	if _, err := propCondition("Dialog", "width>=wide"); err == nil {
		t.Error("width>=wide: want an error")
	}
}

func TestExpectThroughout(t *testing.T) {
	cond, _ := propCondition("InboxRow", "unread=true")
	state := func(unread string) *pageState {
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
	if err == nil || !strings.Contains(err.Error(), "stopped holding") || !strings.Contains(err.Error(), `saw unread "false"`) {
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

func TestQueryCondition(t *testing.T) {
	st := &pageState{URL: "http://localhost:5173/my-issues/assigned?peek=WEB-120&latency=0"}
	cases := []struct {
		spec string
		ok   bool
	}{
		{"peek=WEB-120", true},
		{"peek=WEB-130", false},
		{"peek!=WEB-130", true},
		{"peek!=WEB-120", false},
		{"tab=", true},   // absent
		{"peek=", false}, // present
		{"peek!=", true}, // present
		{"tab!=", false},
		// The first operator wins: peek equal to "WEB-120!=x", which it isn't.
		{"peek=WEB-120!=x", false},
	}
	for _, c := range cases {
		cond, err := queryCondition(c.spec)
		if err != nil {
			t.Fatalf("%s: %v", c.spec, err)
		}
		if got := cond.ok(st); got != c.ok {
			t.Errorf("%s: ok = %v, want %v (observed %s)", c.spec, got, c.ok, cond.observed(st))
		}
	}
	if _, err := queryCondition("peek"); err == nil {
		t.Error("--query peek: want an error")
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

func TestClipboardCondition(t *testing.T) {
	cases := []struct {
		name string
		want string
		st   pageState
		ok   bool
		saw  string
	}{
		{"equal", "WEB-1", pageState{Clipboard: "WEB-1", HasClipboard: true}, true, ""},
		{"different", "WEB-2", pageState{Clipboard: "WEB-1", HasClipboard: true}, false, `clipboard "WEB-1"`},
		{"a prefix is not equal", "WEB", pageState{Clipboard: "WEB-1", HasClipboard: true}, false, `clipboard "WEB-1"`},
		{"empty wanted, empty held", "", pageState{HasClipboard: true}, true, ""},
		{"empty wanted, text held", "", pageState{Clipboard: "x", HasClipboard: true}, false, `clipboard "x"`},
		// A sample that never read the clipboard must not pass for an empty one.
		{"empty wanted, not read", "", pageState{}, false, "clipboard not read"},
		{"text wanted, not read", "WEB-1", pageState{}, false, "clipboard not read"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := clipboardCondition(tc.want)
			if got := c.ok(&tc.st); got != tc.ok {
				t.Errorf("ok = %v, want %v", got, tc.ok)
			}
			if !tc.ok {
				if got := c.observed(&tc.st); got != tc.saw {
					t.Errorf("observed = %q, want %q", got, tc.saw)
				}
			}
			if want := fmt.Sprintf("clipboard %q", tc.want); c.desc != want {
				t.Errorf("desc = %q, want %q", c.desc, want)
			}
		})
	}
}
