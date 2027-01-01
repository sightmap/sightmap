// Browser state commands: read what the corpus says about the live page, wait
// for it to say something, and send key sequences. They exist because agents
// driving an app with sightmap were writing `browser eval` scripts to read
// component attributes (most of their evals), and
// `sleep` + eval loops to check results. `get` answers from the corpus's
// extracted properties, `expect` is a wait and an assertion in one command, and
// `keys` sends a whole sequence where they sent one keypress per call.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/sightmap/sightmap/go/browser"
	"github.com/sightmap/sightmap/go/compquery"
	"github.com/sightmap/sightmap/go/sightmap"
)

// componentState is one matched component as `get` and `expect` report it: its
// corpus name, its extracted properties, and the text and focus a check most
// often needs. Properties are exactly the corpus's `properties:` for the
// component, so what an agent can read is what the corpus defines.
type componentState struct {
	Component string            `json:"component"`
	Props     map[string]string `json:"props,omitempty"`
	Text      string            `json:"text,omitempty"`
	Visible   bool              `json:"visible"`
	Focused   bool              `json:"focused,omitempty"`
	// Value is the live value of the form control the component is, or holds
	// (its first descendant control), as the accessibility tree reports it;
	// HasValue says there is such a control and privacy does not withhold it, so
	// a cleared input reads "" and a component with no control reads nothing.
	Value    string `json:"-"`
	HasValue bool   `json:"-"`
	// DeclaresValue says the matched definition declares a `value` property. The
	// corpus then owns that name even when it resolved to nothing (absent, or
	// withheld by privacy), so the built-in never stands in for it
	// (spec/v1/schema.md: SDKs prefer a declared `value`).
	DeclaresValue bool `json:"-"`
	// Styles are the computed CSS values asked for with `style:NAME` fields
	// (kebab-case NAME), read from the component's own element.
	Styles map[string]string `json:"-"`
	// id is the node's data-sightmap-id, which a style read addresses it by.
	id string
	// Box is the viewport bounding box in CSS pixels, nil when the tree carried
	// none. It feeds the built-in x, y, width, height, right and bottom.
	Box *sightmap.Bounds `json:"-"`
	// Ancestors are the matched components above this one, outermost first. They
	// feed the `Component.property` fields (see field).
	Ancestors []ancestorState `json:"-"`
}

// pageState is the live page as the state commands see it: the URL, the title,
// and every node matching a query, in document order.
type pageState struct {
	URL   string
	Title string
	Nodes []componentState
}

// readState extracts the live tree once, applies the corpus and returns every
// candidate for q (all of them; `#N` picks one). Focus comes from the page's
// active element, read in the same round trip as the URL and title. A nil q
// reads only the URL and title: no extraction, so `get page` and `expect --url`
// work on a page the corpus does not match and poll cheaply.
//
// styles are the CSS properties to read for each match (the `style:NAME` fields
// the caller will ask for); none reads none.
//
// The extraction runs first because it stamps the data-sightmap-id the focus
// lookup reads.
func readState(ctx context.Context, conn *browser.CDPConn, sightmapDir string, q *compquery.Query, styles []string) (*pageState, error) {
	if q == nil {
		return readMeta(ctx, conn).state(nil), nil
	}
	ex, err := readExtraction(ctx, conn, sightmapDir)
	if err != nil {
		return nil, err
	}
	st := ex.state(q)
	if err := readStyles(ctx, conn, st, styles); err != nil {
		return nil, err
	}
	return st, nil
}

// readStyles fills in each node's computed CSS values for styles, in one round
// trip (per frame) for all of them. No styles, or no nodes, reads nothing.
func readStyles(ctx context.Context, conn *browser.CDPConn, st *pageState, styles []string) error {
	if len(styles) == 0 || len(st.Nodes) == 0 {
		return nil
	}
	ids := make([]string, len(st.Nodes))
	for i, n := range st.Nodes {
		ids[i] = n.id
	}
	got, err := browser.ComputedStyles(ctx, conn, ids, styles)
	if err != nil {
		return err
	}
	for i := range st.Nodes {
		st.Nodes[i].Styles = got[st.Nodes[i].id]
	}
	return nil
}

// extraction is one read of the live page: its component tree matched against
// the corpus, plus the page's URL, title and the component holding focus. Any
// number of queries can be answered from it (see state), so a caller with
// several queries extracts once.
type extraction struct {
	URL     string `json:"url"`
	Title   string `json:"title"`
	FocusID string `json:"focus"`
	// page is the tree with the corpus applied; nil for a readMeta read.
	page *matchedPage
}

// readMeta reads the page's URL, title and focus alone. A failed read leaves
// them empty, as `get page` always has.
func readMeta(ctx context.Context, conn *browser.CDPConn) *extraction {
	ex := &extraction{}
	raw, err := browser.EvalJSON(ctx, conn, `(() => { let a = document.activeElement; while (a && a.shadowRoot && a.shadowRoot.activeElement) a = a.shadowRoot.activeElement; const host = a && a.closest ? a.closest('[data-sightmap-id]') : null; return { url: location.href, title: document.title, focus: host ? host.getAttribute('data-sightmap-id') : '' }; })()`)
	if err == nil {
		_ = json.Unmarshal(raw, ex)
	}
	return ex
}

// readExtraction extracts the live tree once, applies the corpus, and reads
// the focus. The extraction runs first because it stamps the data-sightmap-id
// the focus lookup reads.
func readExtraction(ctx context.Context, conn *browser.CDPConn, sightmapDir string) (*extraction, error) {
	page, err := extractMatchedPage(ctx, conn, sightmapDir)
	if err != nil {
		return nil, err
	}
	ex := readMeta(ctx, conn)
	ex.page = page
	return ex, nil
}

// state is the page as the state commands see it for q: every candidate, or
// the one `#N` picks. A nil q is the URL and title alone.
func (ex *extraction) state(q *compquery.Query) *pageState {
	st := &pageState{URL: ex.URL, Title: ex.Title}
	if q == nil {
		return st
	}
	cands := compquery.FindCandidates(ex.page.root, ex.page.matches, ex.page.queryProps(ex.FocusID, q), q)
	if q.Index >= 0 {
		if q.Index < len(cands) {
			cands = cands[q.Index : q.Index+1]
		} else {
			cands = nil
		}
	}
	for _, n := range cands {
		cs := ex.page.nodeState(n, ex.FocusID)
		cs.Ancestors = ex.page.ancestorsOf(n)
		st.Nodes = append(st.Nodes, cs)
	}
	return st
}

// readValue is the live value n reports, and whether it reports one: the value
// of its control (see valueControl) unless nothing is there to read. A masked or
// blocked control's value is the content SEP-0009 withholds, and a password
// input's value is never read.
func readValue(n *sightmap.ComponentNode, privacyOf func(*sightmap.ComponentNode) string) (string, bool) {
	c := valueControl(n)
	if c == nil || isPassword(c) {
		return "", false
	}
	if pr := privacyOf(c); pr == "block" || pr == "mask" {
		return "", false
	}
	return c.Value, true
}

// valueControl is the form control whose value n reports: n itself when it is
// one, else the first control among its descendants in document order, so a
// component that wraps its input (a labelled field) reads the input's value as
// `focused` reads focus inside it. It does not look into a child frame, which
// is a page of its own. Nil when there is none.
func valueControl(n *sightmap.ComponentNode) *sightmap.ComponentNode {
	if isValueControl(n) {
		return n
	}
	for _, c := range n.Children {
		if c.IsFrameRoot() {
			continue
		}
		if v := valueControl(c); v != nil {
			return v
		}
	}
	return nil
}

// valueRoles are the accessibility roles of controls that hold a value the user
// edits or picks.
var valueRoles = map[string]bool{"textbox": true, "searchbox": true, "combobox": true, "spinbutton": true, "slider": true}

// nonValueInputs are the <input> types that have no value to read: their state
// is `checked`, or they are buttons. (A password input has a value but never
// reports it; see isPassword.)
var nonValueInputs = map[string]bool{"checkbox": true, "radio": true, "button": true, "submit": true, "reset": true, "image": true, "hidden": true, "file": true}

// isValueControl reports whether n is a form control with a live value: an
// input of a type that has one, a textarea, a select, a contenteditable region,
// or a node the accessibility tree gives a value role (a custom textbox). A
// control whose value is empty still counts, so an emptied field reads "".
func isValueControl(n *sightmap.ComponentNode) bool {
	if n.Value != "" || valueRoles[n.Role] {
		return true
	}
	el := n.Element
	if el == nil {
		return false
	}
	switch strings.ToLower(el.Tag) {
	case "textarea", "select":
		return true
	case "input":
		return !nonValueInputs[strings.ToLower(el.Attrs["type"])]
	}
	// Only "", "true" and "plaintext-only" make an editing host; any other
	// token ("false", or an invalid one like "off") inherits, so the element is
	// not one and the search goes on into its children.
	if ce, has := el.Attrs["contenteditable"]; has {
		switch strings.ToLower(strings.TrimSpace(ce)) {
		case "", "true", "plaintext-only":
			return true
		}
	}
	return false
}

// isPassword reports whether n is a password input. Its value is never read,
// whatever Chrome puts in the AX value: that must not depend on the browser
// masking what the user typed.
func isPassword(n *sightmap.ComponentNode) bool {
	el := n.Element
	return el != nil && strings.EqualFold(el.Tag, "input") && strings.EqualFold(strings.TrimSpace(el.Attrs["type"]), "password")
}

// containsID reports whether id is n or one of its descendants: focus inside a
// component (its input, say) counts as the component being focused.
func containsID(n *sightmap.ComponentNode, id string) bool {
	if n.Id == id {
		return true
	}
	for _, c := range n.Children {
		if containsID(c, id) {
			return true
		}
	}
	return false
}

// ── get ───────────────────────────────────────────────────────────────────────

func runGet(args []string) error {
	fs := flag.NewFlagSet("get", flag.ContinueOnError)
	addrFlag := fs.String("addr", "", "CDP address (default: the session for --sightmap-dir)")
	tabFlag := fs.String("tab", "", "Target tab ID (from 'browser start' output)")
	sightmapDirFlag := fs.String("sightmap-dir", ".sightmap", "Path to .sightmap/ dir")
	propsFlag := fs.String("props", "", "Comma-separated properties to print (default: all, with text cut to 80 characters; 'text', 'visible', 'focused', 'value', 'style:CSS-PROPERTY' and the box work too; 'Component.property', like 'Row.group', reads the nearest enclosing component of that name)")
	countFlag := fs.Bool("count", false, "Print only how many components match")
	limitFlag := fs.Int("limit", 25, "Print at most N matches (0 = all); the rest are counted")
	queries, err := parseFlagsAroundArgs(fs, args)
	if err != nil {
		return err
	}
	if len(queries) == 0 {
		return fmt.Errorf("usage: browser get QUERY... [--props a,b] [--count] [--limit N]\n" +
			"  prints each match's corpus properties (and text, visibility, focus) as JSON, one line per match\n" +
			"  QUERY: a component query (IssueRow, IssueRow[identifier=WEB-143], ViewBar Tab#1); 'page' prints url and title, 'clipboard' the clipboard's text as {\"text\": ...}\n" +
			"  examples: get 'IssueRow[identifier=WEB-143]' --props status,priority   get IssueRow --props identifier,group\n" +
			"            get IssueRow --count   get page   get clipboard")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	conn, err := browser.Connect(resolveCDPAddr(*addrFlag, *sightmapDirFlag), *tabFlag)
	if err != nil {
		return err
	}
	defer conn.Close()

	fields := splitList(*propsFlag)
	for _, qs := range queries {
		if qs == "page" {
			st, err := readState(ctx, conn, *sightmapDirFlag, nil, nil)
			if err != nil {
				return err
			}
			printJSONLine(map[string]string{"url": st.URL, "title": st.Title})
			continue
		}
		if qs == "clipboard" {
			text, err := browser.ReadClipboard(ctx, conn)
			if err != nil {
				return err
			}
			printJSONLine(map[string]string{"text": text})
			continue
		}
		q, err := compquery.ParseQuery(qs)
		if err != nil {
			return err
		}
		st, err := readState(ctx, conn, *sightmapDirFlag, q, styleNamesIn(fields))
		if err != nil {
			return err
		}
		if *countFlag {
			if len(queries) > 1 {
				fmt.Printf("%s\t%d\n", qs, len(st.Nodes))
			} else {
				fmt.Println(len(st.Nodes))
			}
			continue
		}
		if len(st.Nodes) == 0 {
			return fmt.Errorf("get: no component matches %s%s", q, nearMiss(ctx, conn, *sightmapDirFlag, q))
		}
		shown := st.Nodes
		if *limitFlag > 0 && len(shown) > *limitFlag {
			shown = shown[:*limitFlag]
		}
		for _, n := range shown {
			printJSONLine(project(n, fields))
		}
		if len(shown) < len(st.Nodes) {
			fmt.Fprintf(os.Stderr, "... %d more %s (--limit 0 for all, --count for the number, or narrow the query)\n", len(st.Nodes)-len(shown), q)
		}
	}
	return nil
}

// project picks fields out of a component's state for printing. With no fields
// it prints the component, every property, and the text.
func project(n componentState, fields []string) map[string]any {
	out := map[string]any{}
	if len(fields) == 0 {
		out["component"] = n.Component
		for k, v := range n.Props {
			out[k] = v
		}
		if n.Text != "" {
			out["text"] = clip(n.Text, 80)
		}
		if _, own := n.Props["focused"]; n.Focused && !own {
			out["focused"] = true
		}
		if _, own := n.Props["value"]; n.HasValue && n.Value != "" && !own && !n.DeclaresValue {
			out["value"] = clip(n.Value, 80)
		}
		return out
	}
	for _, f := range fields {
		if v, ok := field(n, f); ok {
			out[f] = v
		} else {
			out[f] = nil
		}
	}
	return out
}

// field reads one named value off a component: a corpus property, or one of the
// built-ins text, visible, focused, value, style:CSS-PROPERTY (computed style)
// and the box (x or left, y or top, width, height, right, bottom: viewport CSS
// pixels). The corpus wins: an app whose rows carry their own `focused` (a
// data-focused hook) keeps its meaning. `Component.property` reads a corpus
// property of the nearest enclosing component of that name (`Row.group`
// of an Icon is the group of the row it is in), so the rows of a deeper
// component can be told apart by what encloses them.
func field(n componentState, name string) (string, bool) {
	if v, ok := n.Props[name]; ok {
		return v, true
	}
	if comp, prop, ok := ancestorField(name); ok {
		for i := len(n.Ancestors) - 1; i >= 0; i-- {
			if a := n.Ancestors[i]; a.Component == comp {
				v, has := a.Props[prop]
				return v, has
			}
		}
		return "", false
	}
	switch name {
	case "text":
		return n.Text, true
	case "visible":
		return strconv.FormatBool(n.Visible), true
	case "focused":
		return strconv.FormatBool(n.Focused), true
	case "value":
		if n.DeclaresValue {
			return "", false
		}
		return n.Value, n.HasValue
	}
	if p, ok := styleProp(name); ok {
		v, has := n.Styles[p]
		return v, has
	}
	if n.Box != nil {
		b := n.Box
		switch name {
		case "x", "left":
			return strconv.Itoa(b.X), true
		case "y", "top":
			return strconv.Itoa(b.Y), true
		case "width":
			return strconv.Itoa(b.Width), true
		case "height":
			return strconv.Itoa(b.Height), true
		case "right":
			return strconv.Itoa(b.X + b.Width), true
		case "bottom":
			return strconv.Itoa(b.Y + b.Height), true
		}
	}
	return "", false
}

// ancestorField splits `Component.property`: a component name, by the rules a
// component query uses (so a lowercase corpus name works), and a property of it.
func ancestorField(name string) (comp, prop string, ok bool) {
	comp, prop, ok = strings.Cut(name, ".")
	if !ok || prop == "" || !compquery.IsName(comp) {
		return "", "", false
	}
	return comp, prop, true
}

// nearMiss says what the page has instead, for a query that matched nothing:
// how many of the target component there are and which values its predicate
// properties take, so the caller can fix the query without another round trip.
func nearMiss(ctx context.Context, conn *browser.CDPConn, sightmapDir string, q *compquery.Query) string {
	target := q.Parts[len(q.Parts)-1]
	bare := &compquery.Query{Parts: []compquery.Part{{Name: target.Name}}, Index: -1}
	st, err := readState(ctx, conn, sightmapDir, bare, nil)
	if err != nil {
		return ""
	}
	if len(st.Nodes) == 0 {
		return fmt.Sprintf(" (no %s on the page at %s)", target.Name, st.URL)
	}
	var b strings.Builder
	fmt.Fprintf(&b, " (%d %s on the page", len(st.Nodes), target.Name)
	for _, pr := range target.Preds {
		seen := map[string]bool{}
		var vals []string
		for _, n := range st.Nodes {
			if v, ok := field(n, pr.Prop); ok && !seen[v] {
				seen[v] = true
				vals = append(vals, strconv.Quote(v))
			}
		}
		if len(vals) == 0 {
			fmt.Fprintf(&b, "; none has a %q property", pr.Prop)
			continue
		}
		if len(vals) > 8 {
			vals = append(vals[:8], "...")
		}
		fmt.Fprintf(&b, "; %s is %s", pr.Prop, strings.Join(vals, ", "))
	}
	return b.String() + ")"
}

// ── keys ──────────────────────────────────────────────────────────────────────

func runKeys(args []string) error {
	fs := flag.NewFlagSet("keys", flag.ContinueOnError)
	addrFlag := fs.String("addr", "", "CDP address (default: the session for --sightmap-dir)")
	tabFlag := fs.String("tab", "", "Target tab ID (from 'browser start' output)")
	sightmapDirFlag := fs.String("sightmap-dir", ".sightmap", "Path to .sightmap/ dir (for --focus queries)")
	focusFlag := fs.String("focus", "", "Component query (or probe id) to give keyboard focus first")
	var typeFlags multiFlag
	fs.Var(&typeFlags, "type", "Text to type, one character at a time, at its place among the keys (repeatable)")
	delayMs := fs.Int("delay-ms", 50, "Pause between keys, so key handlers and sequence timers see them apart")
	settle := addSettleFlag(fs)
	human := addHumanFlags(fs)
	keys, err := parseFlagsAroundArgs(fs, args)
	if err != nil {
		return err
	}
	if len(keys) == 0 && len(typeFlags) == 0 {
		return fmt.Errorf("usage: browser keys KEY... [--type TEXT]... [--focus QUERY] [--delay-ms N] [--settle]\n" +
			"  presses each KEY (a key or chord, as for keypress) and types each --type TEXT, in the order given\n" +
			"  examples: keys g m   keys Meta+k --type prio Enter   keys f --type Labels Enter --type Bug Enter\n" +
			"            keys --focus CommentComposer --type 'Looks good' Meta+Enter")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	conn, err := browser.Connect(resolveCDPAddr(*addrFlag, *sightmapDirFlag), *tabFlag)
	if err != nil {
		return err
	}
	defer conn.Close()
	if err := foreground(ctx, conn); err != nil {
		return err
	}
	defer human.start(conn, *sightmapDirFlag)()
	if *focusFlag != "" {
		node, err := resolveTarget(ctx, conn, *sightmapDirFlag, *focusFlag)
		if err != nil {
			return err
		}
		if err := browser.Focus(ctx, conn, node); err != nil {
			return err
		}
	}
	if err := armSettle(ctx, conn, *settle); err != nil {
		return err
	}
	pause := time.Duration(*delayMs) * time.Millisecond
	var parts []string
	for _, s := range keySteps(args, keys) {
		var err error
		if s.typed {
			err = browser.TypeText(ctx, conn, s.text)
			parts = append(parts, strconv.Quote(s.text))
		} else {
			err = browser.KeyPress(ctx, conn, s.text)
			parts = append(parts, s.text)
		}
		if err != nil {
			return err
		}
		time.Sleep(pause)
	}
	fmt.Fprintf(os.Stderr, "pressed %s\n", strings.Join(parts, " "))
	return settleAfter(ctx, conn, *settle)
}

// keyStep is one step of a `keys` call: a key to press, or text to type.
type keyStep struct {
	text  string
	typed bool
}

// keySteps puts the keys and the --type texts back in the order they were
// given. The flag package separates them (`keys f --type Labels Enter --type Bug
// Enter` parses as keys [f Enter Enter] and two type values), so the order is
// read from the original arguments. Other flags and their values are skipped.
func keySteps(args, keys []string) []keyStep {
	var steps []keyStep
	ki := 0
	for i := 0; i < len(args); i++ {
		a := args[i]
		name, val, hasVal := strings.Cut(strings.TrimLeft(a, "-"), "=")
		if strings.HasPrefix(a, "-") && a != "-" {
			switch name {
			case "type":
				if !hasVal && i+1 < len(args) {
					i++
					val = args[i]
				}
				steps = append(steps, keyStep{text: val, typed: true})
			case "settle", "human":
				// bool flags: no value follows
			default:
				if !hasVal {
					i++ // skip the value of --focus, --delay-ms, --addr, ...
				}
			}
			continue
		}
		if ki < len(keys) && a == keys[ki] {
			steps = append(steps, keyStep{text: a})
			ki++
		}
	}
	for ; ki < len(keys); ki++ {
		steps = append(steps, keyStep{text: keys[ki]})
	}
	return steps
}

// ── settle ─────────────────────────────────────────────────────────────────────

// settleQuiet is how long the DOM must stay unchanged, with no fetch in
// flight, for the page to count as settled; settleMax caps the wait.
// redirectFloor is the least time navigate watches for a client-side redirect
// after load, even on a page that renders and goes quiet sooner.
const (
	settleQuiet   = 300 * time.Millisecond
	settleMax     = 5 * time.Second
	redirectFloor = 1 * time.Second
)

// addSettleFlag registers --settle on an action's flag set. Waiting after an
// action stays the caller's explicit choice (an action never waits on its own),
// but it is one flag instead of a separate sleep.
func addSettleFlag(fs *flag.FlagSet) *bool {
	return fs.Bool("settle", false, "After acting, wait until the DOM has been quiet for 300 ms with no fetch in flight (at most 5 s), instead of a sleep")
}

// armSettle starts counting the page's requests in flight when --settle was
// given. Call it just before the action, so a request the action starts is
// counted from the moment it is sent.
func armSettle(ctx context.Context, conn *browser.CDPConn, settle bool) error {
	if !settle {
		return nil
	}
	return browser.ArmSettle(ctx, conn)
}

// settleAfter waits for the page to settle when asked, and says how long it
// took on stderr, so a caller sees both that it waited and that it can stop
// sleeping.
func settleAfter(ctx context.Context, conn *browser.CDPConn, settle bool) error {
	if !settle {
		return nil
	}
	r, err := browser.WaitSettled(ctx, conn, settleQuiet, settleMax)
	if err != nil {
		return err
	}
	if r.Quiet {
		fmt.Fprintf(os.Stderr, "settled in %dms\n", r.Elapsed.Milliseconds())
	} else {
		fmt.Fprintf(os.Stderr, "still changing after %dms (an animation or a poll?); expect a specific result instead\n", r.Elapsed.Milliseconds())
	}
	return nil
}

// takeSettle removes a --settle flag from args for the commands that parse
// their arguments by hand (navigate). It accepts every form the flag package
// does for a bool: --settle, -settle, and --settle=VALUE / -settle=VALUE with a
// strconv.ParseBool value; the last occurrence wins, as with flag.
func takeSettle(args []string) (bool, []string) {
	out := args[:0:0]
	settle := false
	for _, a := range args {
		name, value, hasValue := strings.Cut(strings.TrimLeft(a, "-"), "=")
		if !strings.HasPrefix(a, "-") || name != "settle" {
			out = append(out, a)
			continue
		}
		settle = true
		if hasValue {
			if b, err := strconv.ParseBool(value); err == nil {
				settle = b
			}
		}
	}
	return settle, out
}

// ── helpers ───────────────────────────────────────────────────────────────────

// clip shortens s to at most n runes, marking the cut.
func clip(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}

// multiFlag collects a repeatable string flag.
type multiFlag []string

func (m *multiFlag) String() string     { return strings.Join(*m, ",") }
func (m *multiFlag) Set(v string) error { *m = append(*m, v); return nil }

func splitList(s string) []string {
	if s == "" {
		return nil
	}
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// printJSONLine prints v as one line of JSON with sorted keys, so output is
// stable across runs and easy to grep.
func printJSONLine(v any) {
	if m, ok := v.(map[string]any); ok {
		keys := make([]string, 0, len(m))
		for k := range m {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		// "component" first reads better.
		sort.SliceStable(keys, func(i, j int) bool { return keys[i] == "component" && keys[j] != "component" })
		var b strings.Builder
		b.WriteByte('{')
		for i, k := range keys {
			if i > 0 {
				b.WriteByte(',')
			}
			kb, _ := json.Marshal(k)
			vb, _ := json.Marshal(m[k])
			b.Write(kb)
			b.WriteByte(':')
			b.Write(vb)
		}
		b.WriteByte('}')
		fmt.Println(b.String())
		return
	}
	out, _ := json.Marshal(v)
	fmt.Println(string(out))
}
