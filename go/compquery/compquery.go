// Package compquery implements the component-query DSL: a CSS-shaped language
// for addressing elements by their sightmap identity (component name +
// extracted properties + descendant chain) rather than by an ephemeral probe
// id. It is a deliberately separate engine from package sel (which matches CSS
// selectors against DOM SelectorParts); the two share concepts but not code,
// because compquery matches against component names and human-facing extracted
// property values, not DOM tokens.
//
// Grammar (descendant combinator only; target is the LAST component):
//
//	query     := component (WS component)* ('#' index)?
//	component := Name ('[' predicate ']')*
//	predicate := Name op value (WS 'i')?
//	op        := '=' | '^=' | '*='        // exact | prefix | substring
//	           | '!='                      // differs (an absent property reads as empty)
//	           | '>=' | '<=' | '>' | '<'   // ordering: numbers when both sides are, else strings
//	value     := '"' ... '"' | bareword
//	index     := digits                    // 0-based occurrence selector
//
// Examples:
//
//	FulfillmentTileButton[label=deliveryTile]
//	ProductCard[sku=12345]
//	ProductCard[name^="Webber grill" i]   // case-insensitive prefix
//	LoginForm UserNameInput               // descendant chain; target = UserNameInput
//	FulfillmentTileButton#1               // pick occurrence 1 (0-based)
//	Row[state_type!=canceled]             // not canceled, or no state_type at all
//	Row[note!=""]                         // has a non-empty note
//	Row[note=""]                          // has no note (absent or empty)
//	Row[count>=2]                         // numeric: 10 >= 2
//	Row[due<2026-01-01]                   // not numeric: compared as strings
//
// The ordering operators compare as numbers when both the property value and
// the operand (after trimming white space) are plain decimal numbers: an
// integer or a decimal fraction, with an optional sign and exponent. Two
// integers compare exactly (strconv.ParseInt, so integers above 2^53 stay
// distinct); any other pair of numbers compares as floats (strconv.ParseFloat).
// Anything else is a string, including "Inf", "NaN" and hex ("0x10", or the
// hex float "0x1p4" that ParseFloat would read). Strings compare in string
// order (so ISO dates order correctly); `i` lower-cases both sides of a string
// comparison. A property the component does not carry never satisfies an
// ordering, nor `^=` or `*=`, nor `=` with a value. It reads as empty, since
// sightmap omits a property whose value is empty: `[note=""]` holds for a row
// without `note`, `[note!=""]` does not, and `[note!=x]` does.
package compquery

import (
	"cmp"
	"errors"
	"fmt"
	"github.com/sightmap/sightmap/go/sightmap"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Query is a parsed component query: a descendant chain of component matchers
// plus an optional occurrence index. The target is the last Part; earlier Parts
// are ancestor scoping under descendant semantics.
type Query struct {
	Parts []Part
	Index int // 0-based occurrence to select among candidates; -1 when unset
}

// Part matches a single component: a name plus zero or more property predicates,
// all of which must hold.
type Part struct {
	Name  string
	Preds []Predicate
}

// Predicate is a single property constraint on a component.
type Predicate struct {
	Prop string
	Op   string // one of ops
	Val  string
	CI   bool // case-insensitive comparison
}

// ops lists the predicate operators. The parser tries them in this order, so a
// two-character operator is never read as its one-character prefix (">=" is not
// ">" then "=").
var ops = []string{"^=", "*=", "!=", ">=", "<=", "=", ">", "<"}

// Match reports whether props satisfies the predicate. A missing property is an
// empty one (sightmap omits a property whose value is empty), so it satisfies
// `!=` and `=""` and nothing else.
func (pr Predicate) Match(props map[string]string) bool {
	v, ok := props[pr.Prop]
	if !ok && pr.Op != "!=" && !(pr.Op == "=" && pr.Val == "") {
		return false
	}
	a, b := v, pr.Val
	if pr.CI {
		a = strings.ToLower(a)
		b = strings.ToLower(b)
	}
	switch pr.Op {
	case "=":
		return a == b
	case "!=":
		return a != b
	case "^=":
		return strings.HasPrefix(a, b)
	case "*=":
		return strings.Contains(a, b)
	case ">=", "<=", ">", "<":
		return ordered(pr.Op, v, pr.Val, a, b)
	default:
		return false
	}
}

// ordered applies an ordering operator: as numbers when the raw property value
// and operand both are plain decimal numbers (see decimal), otherwise as
// strings (a, b are the already case-folded forms, used only for the string
// comparison). Two integers compare exactly, since a float64 cannot tell apart
// integers above 2^53; anything else numeric compares as floats.
func ordered(op, v, val, a, b string) bool {
	var c int
	v, val = strings.TrimSpace(v), strings.TrimSpace(val)
	if m, errm := strconv.ParseInt(v, 10, 64); errm == nil {
		if n, errn := strconv.ParseInt(val, 10, 64); errn == nil {
			return orderHolds(op, cmp.Compare(m, n))
		}
	}
	x, okx := parseDecimal(v)
	y, oky := parseDecimal(val)
	if okx && oky {
		switch {
		case x < y:
			c = -1
		case x > y:
			c = 1
		case x != y: // NaN is unordered, so no ordering holds
			return false
		}
	} else {
		c = strings.Compare(a, b)
	}
	return orderHolds(op, c)
}

// decimal matches a plain decimal number: an integer or a decimal fraction,
// with an optional sign and exponent. strconv.ParseFloat alone is wider ("inf",
// "nan", hex floats, underscores), and those must read as strings.
var decimal = regexp.MustCompile(`^[+-]?([0-9]+\.?[0-9]*|\.[0-9]+)([eE][+-]?[0-9]+)?$`)

// parseDecimal parses s as a plain decimal number. A value too large for a
// float64 is not a number either.
func parseDecimal(s string) (float64, bool) {
	if !decimal.MatchString(s) {
		return 0, false
	}
	f, err := strconv.ParseFloat(s, 64)
	return f, err == nil
}

// orderHolds reports whether a comparison result c satisfies the ordering op.
func orderHolds(op string, c int) bool {
	switch op {
	case ">=":
		return c >= 0
	case "<=":
		return c <= 0
	case ">":
		return c > 0
	default:
		return c < 0
	}
}

// String renders the query in canonical form (round-trips through ParseQuery
// up to whitespace and quoting). Used in error messages.
func (q *Query) String() string {
	var b strings.Builder
	for i, p := range q.Parts {
		if i > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(p.Name)
		for _, pr := range p.Preds {
			fmt.Fprintf(&b, "[%s%s%q", pr.Prop, pr.Op, pr.Val)
			if pr.CI {
				b.WriteString(" i")
			}
			b.WriteByte(']')
		}
	}
	if q.Index >= 0 {
		fmt.Fprintf(&b, "#%d", q.Index)
	}
	return b.String()
}

// Resolve finds the single component node matching q. matches maps tree nodes to
// their sightmap identity; props maps node id -> extracted property values
// (keyed by sightmap.ComponentNode.Id). It returns a descriptive error when nothing
// matches, or when several components match and no occurrence index (#N)
// disambiguates.
func Resolve(
	root *sightmap.ComponentNode,
	matches map[*sightmap.ComponentNode]*sightmap.ComponentMatch,
	props map[string]map[string]string,
	q *Query,
) (*sightmap.ComponentNode, error) {
	cands := FindCandidates(root, matches, props, q)
	if len(cands) == 0 {
		return nil, fmt.Errorf("no component matches query %s", q)
	}
	if q.Index >= 0 {
		if q.Index >= len(cands) {
			return nil, fmt.Errorf("query %s: index %d out of range (%d match(es))", q, q.Index, len(cands))
		}
		return cands[q.Index], nil
	}
	if len(cands) == 1 {
		return cands[0], nil
	}
	return nil, ambiguityError(q, cands, matches, props)
}

// Present reports whether q matches at least one node in the tree — the
// existence predicate a wait needs (`browser expect QUERY`). Unlike Resolve, several
// matches count as present rather than an ambiguity error: multiple matches are
// proof the component is on the page, which is exactly what a caller waiting for
// it wants. When q carries an occurrence index (#N), Present holds only once
// that occurrence exists (N in range), mirroring Resolve's bounds check without
// treating an as-yet-unreached occurrence as an error. Resolve stays strict for
// the interaction commands (click/fill/hover), which need a single target.
func Present(
	root *sightmap.ComponentNode,
	matches map[*sightmap.ComponentNode]*sightmap.ComponentMatch,
	props map[string]map[string]string,
	q *Query,
) bool {
	cands := FindCandidates(root, matches, props, q)
	if q.Index >= 0 {
		return q.Index < len(cands)
	}
	return len(cands) > 0
}

// FindCandidates returns every node satisfying q's target part whose matched
// ancestors satisfy the preceding chain parts as an ordered subsequence
// (descendant semantics). Results are in document (pre-order) order.
func FindCandidates(
	root *sightmap.ComponentNode,
	matches map[*sightmap.ComponentNode]*sightmap.ComponentMatch,
	props map[string]map[string]string,
	q *Query,
) []*sightmap.ComponentNode {
	if root == nil || q == nil || len(q.Parts) == 0 {
		return nil
	}
	target := q.Parts[len(q.Parts)-1]
	prefix := q.Parts[:len(q.Parts)-1]

	var out []*sightmap.ComponentNode
	var walk func(node *sightmap.ComponentNode, ancestors []*sightmap.ComponentNode)
	walk = func(node *sightmap.ComponentNode, ancestors []*sightmap.ComponentNode) {
		// A frame is a page of its own: an ancestor outside it does not scope a
		// component inside it (see match/frames.go), so the chain starts afresh
		// at the frame's document.
		if node.IsFrameRoot() {
			ancestors = nil
		}
		if satisfies(node, target, matches, props) && subsequence(prefix, ancestors, matches, props) {
			out = append(out, node)
		}
		next := ancestors
		if matches[node] != nil {
			// Only matched (named) nodes can satisfy chain parts, so only they
			// extend the ancestor scope.
			next = append(append([]*sightmap.ComponentNode(nil), ancestors...), node)
		}
		for _, ch := range node.Children {
			walk(ch, next)
		}
	}
	walk(root, nil)
	return out
}

// satisfies reports whether node is matched as part.Name and all of part's
// predicates hold against the node's extracted properties.
func satisfies(
	node *sightmap.ComponentNode,
	part Part,
	matches map[*sightmap.ComponentNode]*sightmap.ComponentMatch,
	props map[string]map[string]string,
) bool {
	m := matches[node]
	if m == nil || m.Name != part.Name {
		return false
	}
	if len(part.Preds) == 0 {
		return true
	}
	np := props[node.Id]
	for _, pr := range part.Preds {
		if !pr.Match(np) {
			return false
		}
	}
	return true
}

// subsequence reports whether prefix parts appear, in order, among the matched
// ancestors (each ancestor consumed at most once). An empty prefix is satisfied.
func subsequence(
	prefix []Part,
	ancestors []*sightmap.ComponentNode,
	matches map[*sightmap.ComponentNode]*sightmap.ComponentMatch,
	props map[string]map[string]string,
) bool {
	i := 0
	for _, a := range ancestors {
		if i >= len(prefix) {
			break
		}
		if satisfies(a, prefix[i], matches, props) {
			i++
		}
	}
	return i == len(prefix)
}

func ambiguityError(
	q *Query,
	cands []*sightmap.ComponentNode,
	matches map[*sightmap.ComponentNode]*sightmap.ComponentMatch,
	props map[string]map[string]string,
) error {
	var b strings.Builder
	fmt.Fprintf(&b,
		"query %s is ambiguous: %d components match. Add a property predicate or an occurrence index (#N):",
		q, len(cands))
	for i, c := range cands {
		name := ""
		if m := matches[c]; m != nil {
			name = m.Name
		}
		fmt.Fprintf(&b, "\n  #%d  id=%s  %s", i, c.Id, name)
		for _, k := range sortedKeys(props[c.Id]) {
			fmt.Fprintf(&b, " %s=%q", k, props[c.Id][k])
		}
	}
	return errors.New(b.String())
}

func sortedKeys(m map[string]string) []string {
	if len(m) == 0 {
		return nil
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
