package compquery

import (
	"strings"
	"testing"

	"github.com/sightmap/sightmap/go/sightmap"
)

// ── Parser ────────────────────────────────────────────────────────────────────

func TestParseQuery(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want *Query
	}{
		{
			name: "bare name",
			in:   "ProductCard",
			want: &Query{Parts: []Part{{Name: "ProductCard"}}, Index: -1},
		},
		{
			name: "name with exact predicate",
			in:   "FulfillmentTileButton[label=deliveryTile]",
			want: &Query{Parts: []Part{{Name: "FulfillmentTileButton", Preds: []Predicate{{Prop: "label", Op: "=", Val: "deliveryTile"}}}}, Index: -1},
		},
		{
			name: "prefix op + quoted value with space",
			in:   `ProductCard[name^="Webber grill"]`,
			want: &Query{Parts: []Part{{Name: "ProductCard", Preds: []Predicate{{Prop: "name", Op: "^=", Val: "Webber grill"}}}}, Index: -1},
		},
		{
			name: "substring op + case-insensitive flag",
			in:   `ProductCard[name*="weber" i]`,
			want: &Query{Parts: []Part{{Name: "ProductCard", Preds: []Predicate{{Prop: "name", Op: "*=", Val: "weber", CI: true}}}}, Index: -1},
		},
		{
			name: "descendant chain",
			in:   "LoginForm UserNameInput",
			want: &Query{Parts: []Part{{Name: "LoginForm"}, {Name: "UserNameInput"}}, Index: -1},
		},
		{
			name: "occurrence index, no space",
			in:   "FulfillmentTileButton#1",
			want: &Query{Parts: []Part{{Name: "FulfillmentTileButton"}}, Index: 1},
		},
		{
			name: "occurrence index after predicate",
			in:   "Tile[k=v]#2",
			want: &Query{Parts: []Part{{Name: "Tile", Preds: []Predicate{{Prop: "k", Op: "=", Val: "v"}}}}, Index: 2},
		},
		{
			name: "multiple predicates on one component",
			in:   "Card[sku=12345][brand^=Web]",
			want: &Query{Parts: []Part{{Name: "Card", Preds: []Predicate{{Prop: "sku", Op: "=", Val: "12345"}, {Prop: "brand", Op: "^=", Val: "Web"}}}}, Index: -1},
		},
		{
			name: "chain with predicate on ancestor and index",
			in:   `MainPanel LoginForm[state=ready] UserNameInput#0`,
			want: &Query{Parts: []Part{{Name: "MainPanel"}, {Name: "LoginForm", Preds: []Predicate{{Prop: "state", Op: "=", Val: "ready"}}}, {Name: "UserNameInput"}}, Index: 0},
		},
		{
			name: "hyphenated property name",
			in:   "Tile[data-method=delivery]",
			want: &Query{Parts: []Part{{Name: "Tile", Preds: []Predicate{{Prop: "data-method", Op: "=", Val: "delivery"}}}}, Index: -1},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseQuery(tt.in)
			if err != nil {
				t.Fatalf("ParseQuery(%q) error: %v", tt.in, err)
			}
			if !queriesEqual(got, tt.want) {
				t.Errorf("ParseQuery(%q)\n  got  %#v\n  want %#v", tt.in, got, tt.want)
			}
		})
	}
}

func TestParseQuery_ComparisonOps(t *testing.T) {
	tests := []struct {
		in   string
		want Predicate
	}{
		{`Row[state_type!=canceled]`, Predicate{Prop: "state_type", Op: "!=", Val: "canceled"}},
		{`Row[count>=2]`, Predicate{Prop: "count", Op: ">=", Val: "2"}},
		{`Row[count<=2]`, Predicate{Prop: "count", Op: "<=", Val: "2"}},
		{`Row[count>2]`, Predicate{Prop: "count", Op: ">", Val: "2"}},
		{`Row[count<2]`, Predicate{Prop: "count", Op: "<", Val: "2"}},
		{`Row[due<2026-01-01]`, Predicate{Prop: "due", Op: "<", Val: "2026-01-01"}},
		{`Row[note!=""]`, Predicate{Prop: "note", Op: "!=", Val: ""}},
		{`Row[name!="A b" i]`, Predicate{Prop: "name", Op: "!=", Val: "A b", CI: true}},
		{`Row[name>=b i]`, Predicate{Prop: "name", Op: ">=", Val: "b", CI: true}},
		{`Row[ count >= 2 ]`, Predicate{Prop: "count", Op: ">=", Val: "2"}},
		{`Row[n=>2]`, Predicate{Prop: "n", Op: "=", Val: ">2"}}, // the first operator wins; the rest is the value
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			q, err := ParseQuery(tt.in)
			if err != nil {
				t.Fatalf("ParseQuery(%q): %v", tt.in, err)
			}
			if got := q.Parts[0].Preds; len(got) != 1 || got[0] != tt.want {
				t.Errorf("ParseQuery(%q) preds = %+v, want [%+v]", tt.in, got, tt.want)
			}
		})
	}
}

// Query.String renders every operator so that parsing it again gives the same
// query.
func TestQueryStringRoundTrip(t *testing.T) {
	for _, in := range []string{
		`Row[state_type!=canceled]`,
		`Row[count>=2][count<=10]`,
		`Row[count>2][count<10]`,
		`Row[due<2026-01-01]`,
		`Row[note!=""]`,
		`Row[name!="A b" i]`,
		`Shell Row[name^="x" i][n>=1]#2`,
	} {
		q, err := ParseQuery(in)
		if err != nil {
			t.Fatalf("ParseQuery(%q): %v", in, err)
		}
		again, err := ParseQuery(q.String())
		if err != nil {
			t.Fatalf("ParseQuery(String(%q) = %q): %v", in, q.String(), err)
		}
		if !queriesEqual(q, again) {
			t.Errorf("%q: String() = %q does not parse back to the same query", in, q.String())
		}
	}
}

func TestParseQuery_QuotedEscapes(t *testing.T) {
	q, err := ParseQuery(`Card[name="say \"hi\""]`)
	if err != nil {
		t.Fatal(err)
	}
	got := q.Parts[0].Preds[0].Val
	if want := `say "hi"`; got != want {
		t.Errorf("escaped quoted value = %q, want %q", got, want)
	}
}

func TestParseQuery_Errors(t *testing.T) {
	bad := []string{
		"",                        // empty
		"   ",                     // whitespace only
		"#1",                      // index without component
		"Card[]",                  // empty predicate
		"Card[name]",              // missing operator
		"Card[name=]",             // missing value
		`Card[name="unterminated`, // unterminated quote
		"Card[name~=x]",           // unsupported operator
		"Card#",                   // '#' without digits
		"Card#1 Extra",            // trailing content after index
		"Card[name!x]",            // '!' alone is not an operator
		"Card[n>]",                // ordering without a value
		"Card[n>=]",               // ditto, two-character operator
		"Card[n!=]",               // ditto
		"Card[n=~2]x[",            // unterminated predicate after a good one
		"Card[n~2]",               // '~' is no operator
	}
	for _, in := range bad {
		t.Run(in, func(t *testing.T) {
			if _, err := ParseQuery(in); err == nil {
				t.Errorf("ParseQuery(%q) expected error, got nil", in)
			}
		})
	}
}

// ── Predicate matching ──────────────────────────────────────────────────────

func TestParseQuery_OpErrorListsOps(t *testing.T) {
	_, err := ParseQuery("Card[name~=x]")
	if err == nil {
		t.Fatal("expected an error")
	}
	for _, op := range []string{"=", "^=", "*=", "!=", ">=", "<=", ">", "<"} {
		if !strings.Contains(err.Error(), op) {
			t.Errorf("error does not list %q: %v", op, err)
		}
	}
}

// A table of predicate semantics. An absent property reads as empty for `!=`
// only; every other operator is false for it.
func TestPredicateOps(t *testing.T) {
	props := map[string]string{
		"state": "Done", "count": "10", "due": "2026-03-04", "name": "Bob",
		"padded": " 7 ", "empty": "", "big": "9007199254740993",
		"label": "Delivery", "sku": "12345",
		"inf": "Inf", "-inf": "-Inf", "hex": "0x10", "hexfloat": "0x1p4", "nan": "NaN", "exp": "1e3", "frac": ".5",
	}
	p := func(prop, op, val string, ci bool) Predicate { return Predicate{Prop: prop, Op: op, Val: val, CI: ci} }
	tests := []struct {
		name string
		pred Predicate
		want bool
	}{
		// =, ^= and *= with the case flag
		{"eq", p("label", "=", "Delivery", false), true},
		{"eq case matters", p("label", "=", "delivery", false), false},
		{"eq case folded", p("label", "=", "delivery", true), true},
		{"prefix", p("label", "^=", "Del", false), true},
		{"prefix case matters", p("label", "^=", "del", false), false},
		{"prefix case folded", p("label", "^=", "del", true), true},
		{"substring", p("label", "*=", "live", false), true},
		{"eq number", p("sku", "=", "12345", false), true},
		{"eq empty holds for absent", p("missing", "=", "", false), true},
		{"eq value fails for absent", p("missing", "=", "x", false), false},
		// !=
		{"ne differs", p("state", "!=", "canceled", false), true},
		{"ne same", p("state", "!=", "Done", false), false},
		{"ne case differs", p("state", "!=", "done", false), true},
		{"ne case folded", p("state", "!=", "done", true), false},
		{"ne absent vs value", p("note", "!=", "x", false), true},
		{"ne absent vs empty is false", p("note", "!=", "", false), false},
		{"ne present vs empty", p("state", "!=", "", false), true},
		{"ne empty-valued vs empty", p("empty", "!=", "", false), false},
		// numeric ordering: both sides parse
		{"num ge", p("count", ">=", "2", false), true}, // numerically 10 >= 2; as strings "10" < "2" would be false
		{"num ge equal", p("count", ">=", "10", false), true},
		{"num ge float", p("count", ">=", "10.5", false), false},
		{"num le", p("count", "<=", "9", false), false},
		{"num le equal", p("count", "<=", "10.0", false), true},
		{"num gt", p("count", ">", "9.99", false), true},
		{"num gt equal", p("count", ">", "10", false), false},
		{"num lt", p("count", "<", "100", false), true},
		{"num lt equal", p("count", "<", "10", false), false},
		{"num trims the value", p("padded", ">=", "7", false), true},
		{"num trims the operand", p("count", "<=", " 10 ", false), true},
		{"num negative operand", p("count", ">", "-3", false), true},
		{"num ignores i", p("count", ">=", "2", true), true},
		// integers compare exactly: a float64 cannot tell these apart (2^53 + 1)
		{"int big gt", p("big", ">", "9007199254740992", false), true},
		{"int big le", p("big", "<=", "9007199254740992", false), false},
		{"int big ge", p("big", ">=", "9007199254740993", false), true},
		{"int big lt", p("big", "<", "9007199254740993", false), false},
		{"int big lt next", p("big", "<", "9007199254740994", false), true},
		{"int big vs float falls back", p("big", ">", "9007199254740992.0", false), false},
		// a number is a plain decimal: exponents and fractions count, Inf, NaN and hex do not
		{"num exponent", p("exp", ">", "999", false), true},
		{"num leading dot", p("frac", "<", "1", false), true},
		{"num signed operand", p("count", ">=", "+10", false), true},
		// Inf, NaN and hex are strings, though strconv.ParseFloat reads them as numbers.
		// Each case names the answer string order gives and the one a float would.
		{"Inf is a string", p("inf", ">=", "5", false), true},
		{"-Inf is a string", p("-inf", ">", "-5", false), true}, // "-Inf" > "-5"; as floats false
		{"NaN is a string", p("nan", ">", "5", false), true},    // "NaN" > "5"; as floats, NaN orders nothing
		{"NaN equals itself as a string", p("nan", ">=", "NaN", false), true},
		{"hex is a string", p("hex", "<", "5", false), true},            // "0x10" < "5"; as floats 16 < 5 is false
		{"hex float is a string", p("hexfloat", "<", "5", false), true}, // "0x1p4" < "5"; ParseFloat reads it as 16
		{"hex is a string, not 16", p("hex", ">", "1", false), false},   // "0x10" > "1" is false; as floats 16 > 1
		// string ordering: one side is not a number
		{"str lt date", p("due", "<", "2026-04-01", false), true},
		{"str lt date false", p("due", "<", "2026-03-04", false), false},
		{"str le date equal", p("due", "<=", "2026-03-04", false), true},
		{"str gt date", p("due", ">", "2026-01-01", false), true},
		{"str ge word", p("name", ">=", "Alice", false), true},
		{"str lt word", p("name", "<", "Alice", false), false},
		{"str operand not numeric", p("count", "<", "abc", false), true}, // "10" < "abc"
		{"str value not numeric", p("name", ">", "5", false), true},      // "Bob" > "5"
		{"str case matters", p("name", "<", "alice", false), true},       // "Bob" < "alice"
		{"str case folded", p("name", "<", "alice", true), false},        // "bob" < "alice"
		{"str empty operand", p("name", ">", "", false), true},
		{"str empty value is not numeric", p("empty", "<", "1", false), true}, // "" < "1"
		// an absent property never satisfies an ordering
		{"absent ge", p("nope", ">=", "0", false), false},
		{"absent le", p("nope", "<=", "0", false), false},
		{"absent gt", p("nope", ">", "", false), false},
		{"absent lt", p("nope", "<", "z", false), false},
		{"absent lt of empty", p("nope", "<=", "", false), false},
		// an absent property is an empty one: `=""` is the exact negation of `!=""`.
		// It still matches none of = (with a value) ^= *=.
		{"absent eq empty", p("nope", "=", "", false), true},
		{"absent ne empty", p("nope", "!=", "", false), false},
		{"absent prefix empty", p("nope", "^=", "", false), false},
		{"absent substring empty", p("nope", "*=", "", false), false},
		{"unknown op", p("state", "~=", "Done", false), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.pred.Match(props); got != tt.want {
				t.Errorf("%+v.Match = %v, want %v", tt.pred, got, tt.want)
			}
		})
	}
}

// ── Resolution against a tree ────────────────────────────────────────────────

// buildFixture returns a small matched tree plus matches/props maps:
//
//	root
//	├─ MainPanel (m1)
//	│   └─ LoginForm (m2)
//	│       ├─ UserNameInput (u1)
//	│       └─ PasswordInput (p1)
//	└─ TileGroup
//	    ├─ FulfillmentTileButton (t1) label=Pickup
//	    └─ FulfillmentTileButton (t2) label=Delivery
func buildFixture() (*sightmap.ComponentNode, map[*sightmap.ComponentNode]*sightmap.ComponentMatch, map[string]map[string]string) {
	u1 := &sightmap.ComponentNode{Id: "u1"}
	p1 := &sightmap.ComponentNode{Id: "p1"}
	loginForm := &sightmap.ComponentNode{Id: "m2", Children: []*sightmap.ComponentNode{u1, p1}}
	mainPanel := &sightmap.ComponentNode{Id: "m1", Children: []*sightmap.ComponentNode{loginForm}}

	t1 := &sightmap.ComponentNode{Id: "t1"}
	t2 := &sightmap.ComponentNode{Id: "t2"}
	tileGroup := &sightmap.ComponentNode{Id: "g1", Children: []*sightmap.ComponentNode{t1, t2}}

	root := &sightmap.ComponentNode{Id: "root", Children: []*sightmap.ComponentNode{mainPanel, tileGroup}}

	matches := map[*sightmap.ComponentNode]*sightmap.ComponentMatch{
		mainPanel: {Name: "MainPanel"},
		loginForm: {Name: "LoginForm"},
		u1:        {Name: "UserNameInput"},
		p1:        {Name: "PasswordInput"},
		t1:        {Name: "FulfillmentTileButton"},
		t2:        {Name: "FulfillmentTileButton"},
	}
	props := map[string]map[string]string{
		"t1": {"label": "Pickup"},
		"t2": {"label": "Delivery"},
	}
	return root, matches, props
}

func mustResolve(t *testing.T, queryStr string) *sightmap.ComponentNode {
	t.Helper()
	root, matches, props := buildFixture()
	q, err := ParseQuery(queryStr)
	if err != nil {
		t.Fatalf("parse %q: %v", queryStr, err)
	}
	node, err := Resolve(root, matches, props, q)
	if err != nil {
		t.Fatalf("resolve %q: %v", queryStr, err)
	}
	return node
}

func TestResolve_PropertyDisambiguation(t *testing.T) {
	if got := mustResolve(t, "FulfillmentTileButton[label=Delivery]"); got.Id != "t2" {
		t.Errorf("got id %q, want t2", got.Id)
	}
	if got := mustResolve(t, "FulfillmentTileButton[label=Pickup]"); got.Id != "t1" {
		t.Errorf("got id %q, want t1", got.Id)
	}
}

// The new operators filter candidates in a tree, so a query can single out
// the one row that differs or compares.
func TestResolve_ComparisonOps(t *testing.T) {
	a := &sightmap.ComponentNode{Id: "a"}
	b := &sightmap.ComponentNode{Id: "b"}
	c := &sightmap.ComponentNode{Id: "c"}
	root := &sightmap.ComponentNode{Id: "root", Children: []*sightmap.ComponentNode{a, b, c}}
	matches := map[*sightmap.ComponentNode]*sightmap.ComponentMatch{
		a: {Name: "Row"}, b: {Name: "Row"}, c: {Name: "Row"},
	}
	props := map[string]map[string]string{
		"a": {"state_type": "started", "count": "2", "due": "2025-12-31", "note": "call"},
		"b": {"state_type": "canceled", "count": "10", "due": "2026-06-01"},
		"c": {"count": "1", "due": "2026-02-02"},
	}
	ids := func(qs string) string {
		q, err := ParseQuery(qs)
		if err != nil {
			t.Fatalf("parse %q: %v", qs, err)
		}
		var out []string
		for _, n := range FindCandidates(root, matches, props, q) {
			out = append(out, n.Id)
		}
		return strings.Join(out, ",")
	}
	for qs, want := range map[string]string{
		`Row[state_type!=canceled]`: "a,c", // c has no state_type
		`Row[state_type=canceled]`:  "b",
		`Row[note!=""]`:             "a", // has a non-empty note
		`Row[note!=x]`:              "a,b,c",
		`Row[count>=2]`:             "a,b", // numeric: 10 >= 2
		`Row[count<2]`:              "c",
		`Row[due<2026-01-01]`:       "a",
		`Row[due>=2026-01-01]`:      "b,c",
		`Row[state_type>=a]`:        "a,b", // c has none, so no ordering holds
		`Row[count>1][count<10]`:    "a",
	} {
		if got := ids(qs); got != want {
			t.Errorf("%s matched %q, want %q", qs, got, want)
		}
	}
}

func TestResolve_CaseInsensitivePrefix(t *testing.T) {
	if got := mustResolve(t, `FulfillmentTileButton[label^="deliv" i]`); got.Id != "t2" {
		t.Errorf("got id %q, want t2", got.Id)
	}
}

func TestResolve_DescendantChain(t *testing.T) {
	if got := mustResolve(t, "LoginForm UserNameInput"); got.Id != "u1" {
		t.Errorf("got id %q, want u1", got.Id)
	}
	// Deep (non-direct) ancestor still satisfies descendant semantics.
	if got := mustResolve(t, "MainPanel UserNameInput"); got.Id != "u1" {
		t.Errorf("got id %q, want u1", got.Id)
	}
	if got := mustResolve(t, "MainPanel LoginForm PasswordInput"); got.Id != "p1" {
		t.Errorf("got id %q, want p1", got.Id)
	}
}

func TestResolve_OccurrenceIndex(t *testing.T) {
	if got := mustResolve(t, "FulfillmentTileButton#0"); got.Id != "t1" {
		t.Errorf("#0 got id %q, want t1", got.Id)
	}
	if got := mustResolve(t, "FulfillmentTileButton#1"); got.Id != "t2" {
		t.Errorf("#1 got id %q, want t2", got.Id)
	}
}

func TestResolve_AmbiguityError(t *testing.T) {
	root, matches, props := buildFixture()
	q, _ := ParseQuery("FulfillmentTileButton")
	_, err := Resolve(root, matches, props, q)
	if err == nil {
		t.Fatal("expected ambiguity error, got nil")
	}
	msg := err.Error()
	// Candidate list must surface both ids and their distinguishing props.
	for _, want := range []string{"ambiguous", "t1", "t2", "Pickup", "Delivery"} {
		if !strings.Contains(msg, want) {
			t.Errorf("ambiguity error missing %q; got:\n%s", want, msg)
		}
	}
}

// TestPresent is the presence predicate a wait needs (`expect QUERY`): presence, not single-node
// resolution. A query matching several nodes must count as PRESENT (the whole
// point of waiting for a component is that it has appeared), even though the
// very same query is an ambiguity ERROR for Resolve, which the interaction
// commands use because they need one target. This is the regression guard for
// issue #387, where multi-match was mistaken for "not matched yet" and polled to
// a timeout.
func TestPresent(t *testing.T) {
	root, matches, props := buildFixture()

	// Multi-match: Resolve errors (ambiguous), but Present is true.
	multi, _ := ParseQuery("FulfillmentTileButton")
	if _, err := Resolve(root, matches, props, multi); err == nil {
		t.Fatal("precondition: expected FulfillmentTileButton to be ambiguous for Resolve")
	}
	if !Present(root, matches, props, multi) {
		t.Error("Present(FulfillmentTileButton) = false; multiple matches must count as present")
	}

	// Single match and predicate-narrowed queries are present too.
	for _, qs := range []string{
		"UserNameInput",
		`FulfillmentTileButton[label=Delivery]`,
		"LoginForm UserNameInput",
	} {
		q, _ := ParseQuery(qs)
		if !Present(root, matches, props, q) {
			t.Errorf("Present(%q) = false, want true", qs)
		}
	}

	// Absent queries are not present (so a wait keeps polling / times out).
	for _, qs := range []string{
		"NoSuchComponent",
		`FulfillmentTileButton[label=Nope]`,
	} {
		q, _ := ParseQuery(qs)
		if Present(root, matches, props, q) {
			t.Errorf("Present(%q) = true, want false", qs)
		}
	}

	// An occurrence index is present only when that occurrence exists (mirrors
	// Resolve's bounds check, without erroring on an as-yet-unreached index).
	in0, _ := ParseQuery("FulfillmentTileButton#0")
	if !Present(root, matches, props, in0) {
		t.Error("Present(FulfillmentTileButton#0) = false, want true")
	}
	oob, _ := ParseQuery("FulfillmentTileButton#5")
	if Present(root, matches, props, oob) {
		t.Error("Present(FulfillmentTileButton#5) = true, want false (occurrence out of range)")
	}
}

func TestResolve_NoMatch(t *testing.T) {
	root, matches, props := buildFixture()
	for _, qs := range []string{
		"NoSuchComponent",
		"FulfillmentTileButton[label=Nope]",
		"PasswordInput LoginForm", // wrong chain order (target not under ancestor)
	} {
		q, _ := ParseQuery(qs)
		if _, err := Resolve(root, matches, props, q); err == nil {
			t.Errorf("Resolve(%q) expected no-match error, got nil", qs)
		}
	}
}

// A frame is a page of its own: a chain part naming an ancestor outside the
// frame does not scope a component inside it, as for corpus selectors.
func TestFindCandidates_ChainStopsAtFrameBoundary(t *testing.T) {
	inner := &sightmap.ComponentNode{Id: "2_5"}
	doc := &sightmap.ComponentNode{Id: "2_1", FrameURL: "http://x/sandbox", Children: []*sightmap.ComponentNode{inner}}
	frameEl := &sightmap.ComponentNode{Id: "4", Children: []*sightmap.ComponentNode{doc}}
	shell := &sightmap.ComponentNode{Id: "3", Children: []*sightmap.ComponentNode{frameEl}}
	root := &sightmap.ComponentNode{Id: "1", Children: []*sightmap.ComponentNode{shell}}
	frameShell := &sightmap.ComponentNode{Id: "2_2"}
	doc.Children = append(doc.Children, frameShell)
	inner2 := &sightmap.ComponentNode{Id: "2_6"}
	frameShell.Children = []*sightmap.ComponentNode{inner2}
	matches := map[*sightmap.ComponentNode]*sightmap.ComponentMatch{
		shell:      {Name: "Shell"},
		inner:      {Name: "DateWindow"},
		frameShell: {Name: "Shell"},
		inner2:     {Name: "DateWindow"},
	}
	ids := func(qs string) []string {
		q, err := ParseQuery(qs)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, n := range FindCandidates(root, matches, nil, q) {
			out = append(out, n.Id)
		}
		return out
	}
	// The host's Shell does not scope the frame's DateWindow; the frame's own does.
	if got := ids("Shell DateWindow"); len(got) != 1 || got[0] != "2_6" {
		t.Errorf("Shell DateWindow = %v, want only the one under the frame's own Shell [2_6]", got)
	}
	if got := ids("DateWindow"); len(got) != 2 {
		t.Errorf("DateWindow = %v, want both", got)
	}
}

func TestResolve_IndexOutOfRange(t *testing.T) {
	root, matches, props := buildFixture()
	q, _ := ParseQuery("FulfillmentTileButton#5")
	if _, err := Resolve(root, matches, props, q); err == nil {
		t.Error("expected out-of-range error, got nil")
	}
}

// ── helpers ───────────────────────────────────────────────────────────────────

func queriesEqual(a, b *Query) bool {
	if a == nil || b == nil {
		return a == b
	}
	if a.Index != b.Index || len(a.Parts) != len(b.Parts) {
		return false
	}
	for i := range a.Parts {
		pa, pb := a.Parts[i], b.Parts[i]
		if pa.Name != pb.Name || len(pa.Preds) != len(pb.Preds) {
			return false
		}
		for j := range pa.Preds {
			if pa.Preds[j] != pb.Preds[j] {
				return false
			}
		}
	}
	return true
}
