package device

import (
	"cmp"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/sightmap/sightmap/go/projection"
)

// The in-process accessibility tree is flat inside SwiftUI: a row's label and
// its buttons are siblings under the row's cell, whatever stacks the app laid
// them out in. SwiftUI's view graph has those stacks. The tree takes its
// grouping from there: each layout stack the app wrote (an HStack, a VStack,
// ...) becomes a projection.KindStack node around the accessibility elements
// it holds, and the projection keeps it only where it groups two or more
// components. No other graph node shapes the tree, so SwiftUI's private
// wrapper types, which change between releases, never reach a snapshot.
//
// An element belongs to a stack when its identifier, or else its label, is
// under the stack in the graph: an identifier is on the graph's
// AccessibilityAttachmentModifier, a label is a Text's string. Frames would
// not do: inside a ScrollView the graph records positions relative to the
// scrolled content, not the screen. An element with neither (an unlabeled
// image), or whose identifier or label appears more than once in the graph (a
// delete button in every row, a "none" choice in every option group), stays
// where it is: it cannot say which stack holds it.

// layoutStacks are the graph types that are a layout the app wrote.
var layoutStacks = map[string]bool{
	"HStack": true, "VStack": true, "ZStack": true, "LazyVStack": true, "LazyHStack": true,
	"LazyVGrid": true, "LazyHGrid": true, "Grid": true, "GridRow": true,
}

// stackKeys is what one layout stack holds: "id:" plus each identifier and
// "text:" plus each Text string under it in the graph.
type stackKeys map[string]bool

// graphStacks returns what each layout stack in a dump's view graphs holds,
// and the keys (identifiers and Text strings) that appear in more than one
// place, which cannot place an element.
func graphStacks(dump *ProbeDump) (stacks []stackKeys, ambiguous map[string]bool) {
	count := map[string]int{}
	for _, h := range dump.Hosts {
		var roots []*graphNode
		if json.Unmarshal(h.Graph, &roots) != nil {
			continue
		}
		var walk func(n *graphNode) []string
		walk = func(n *graphNode) []string {
			var keys []string
			typ, val := n.prop(propType), n.prop(propValue)
			readable := ""
			if typ != nil {
				readable = typ.Readable
			}
			if id := attachmentIdentifier(readable, val); id != "" {
				keys = append(keys, "id:"+id)
				count["id:"+id]++
			}
			if readable == "Text" {
				if it := textItem(val); it != nil && it.Text != "" {
					keys = append(keys, "text:"+it.Text)
					count["text:"+it.Text]++
				}
			}
			for _, c := range n.Children {
				keys = append(keys, walk(c)...)
			}
			if layoutStacks[strings.SplitN(readable, "<", 2)[0]] && len(keys) > 0 {
				s := stackKeys{}
				for _, k := range keys {
					s[k] = true
				}
				stacks = append(stacks, s)
			}
			return keys
		}
		for _, r := range roots {
			walk(r)
		}
	}
	ambiguous = map[string]bool{}
	for k, n := range count {
		if n > 1 {
			ambiguous[k] = true
		}
	}
	return stacks, ambiguous
}

// elementKeys is what places an element: its identifier, else its label,
// else (a container with neither) what places each of its children. An
// element whose identifier repeats is not placed by its label either: the
// label is usually its row's, and repeats too.
func elementKeys(n *projection.Node, ambiguous map[string]bool) []string {
	var key string
	switch {
	case n.ID != "":
		key = "id:" + n.ID
	case n.Text != "":
		key = "text:" + n.Text
	}
	if key != "" {
		if ambiguous[key] {
			return nil
		}
		return []string{key}
	}
	var keys []string
	for _, k := range n.Kids {
		ks := elementKeys(k, ambiguous)
		if len(ks) == 0 {
			return nil
		}
		keys = append(keys, ks...)
	}
	return keys
}

// groupByStacks nests the siblings in kids under the stacks that hold them,
// innermost stack deepest, and recurses into each sibling's own children. A
// stack holding fewer than two of the siblings is left out. One holding all of
// them stays: whether it adds anything depends on whether their parent
// survives the projection, which decides it (see projection's sole-group rule).
func groupByStacks(kids []*projection.Node, stacks []stackKeys, ambiguous map[string]bool) []*projection.Node {
	for _, k := range kids {
		k.Kids = groupByStacks(k.Kids, stacks, ambiguous)
	}
	if len(kids) < 2 {
		return kids
	}
	keys := make([][]string, len(kids))
	for i, k := range kids {
		keys[i] = elementKeys(k, ambiguous)
	}
	var groups [][]int // each group's members, as indexes into kids
	seen := map[string]bool{}
	for _, s := range stacks {
		var members []int
		for i := range kids {
			if len(keys[i]) > 0 && holdsAll(s, keys[i]) {
				members = append(members, i)
			}
		}
		if len(members) < 2 {
			continue
		}
		key := fmt.Sprint(members)
		if seen[key] {
			continue
		}
		seen[key] = true
		groups = append(groups, members)
	}
	// Larger groups first, so each smaller one nests inside the larger one that
	// holds it. Groups that overlap without nesting (SwiftUI's frames are
	// approximate) keep the first, larger one.
	slices.SortStableFunc(groups, func(a, b []int) int { return cmp.Compare(len(b), len(a)) })
	owner := make([]int, len(kids)) // innermost group of each sibling, -1 for none
	for i := range owner {
		owner[i] = -1
	}
	parent := make([]int, len(groups))
	var kept []int
	for gi, members := range groups {
		p, ok := -2, true
		for _, m := range members {
			if p == -2 {
				p = owner[m]
			} else if owner[m] != p {
				ok = false
				break
			}
		}
		if !ok {
			continue
		}
		parent[gi] = p
		for _, m := range members {
			owner[m] = gi
		}
		kept = append(kept, gi)
	}
	// Build the nesting: each kept group becomes a stack node under its parent
	// group (or at the top), with its members in their original order.
	nodes := map[int]*projection.Node{}
	for _, gi := range kept {
		var members []*projection.Node
		for _, m := range groups[gi] {
			members = append(members, kids[m])
		}
		nodes[gi] = &projection.Node{Kind: projection.KindStack, Ref: &ProbeAX{F: boundsOf(members)}}
	}
	var out []*projection.Node
	placed := map[int]bool{}
	var place func(gi int, n *projection.Node)
	place = func(gi int, n *projection.Node) {
		if gi == -1 {
			out = append(out, n)
			return
		}
		g := nodes[gi]
		g.Kids = append(g.Kids, n)
		if !placed[gi] {
			placed[gi] = true
			place(parent[gi], g)
		}
	}
	for i, k := range kids {
		place(owner[i], k)
	}
	return out
}

func holdsAll(s stackKeys, keys []string) bool {
	for _, k := range keys {
		if !s[k] {
			return false
		}
	}
	return true
}

// boundsOf is the frame around nodes, for the group they become: the group
// is a component a snapshot shows, so it needs a place on screen.
func boundsOf(nodes []*projection.Node) [4]float64 {
	var x0, y0, x1, y1 float64
	first := true
	for _, n := range nodes {
		f := n.Ref.(*ProbeAX).F
		if f[2] <= 0 || f[3] <= 0 {
			continue
		}
		if first {
			x0, y0, x1, y1, first = f[0], f[1], f[0]+f[2], f[1]+f[3], false
			continue
		}
		x0, y0 = min(x0, f[0]), min(y0, f[1])
		x1, y1 = max(x1, f[0]+f[2]), max(y1, f[1]+f[3])
	}
	return [4]float64{x0, y0, x1 - x0, y1 - y0}
}
