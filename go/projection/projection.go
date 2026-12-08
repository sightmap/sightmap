// Package projection reduces a native mobile component tree to the nodes a
// person or an agent can perceive or operate, so that two producers that see
// the same screen differently (the iOS Simulator's accessibility tree through
// `sightmap device`, and a captured session's layer tree through lidar) publish
// the same tree for it.
//
// The rule it implements: a node is a component iff it can be perceived or
// operated as its own thing. That is a control, a node with text of its own, a
// node that carries an app identifier or an app type name, or a named
// structural container (a tab list, a navigation bar). Everything else is
// scaffolding, and its children move up to its parent. A producer may add nodes
// the other cannot see (a decoration the accessibility tree hides), but never
// invents a role.
//
// Layout is a component only where it groups things: a layout stack the app
// wrote (Kind stack: an HStack, a VStack) survives, as an unnamed group, when
// it holds two or more components, and is scaffolding otherwise. Producers
// mark a node as a stack only when it is one; other unnamed containers a
// producer happens to have (a hosting view, a modifier's layer) are not.
//
// Producers adapt their tree to Node first. Kind is the producer's role name:
// Project maps the names either producer uses to one vocabulary (see
// CanonicalKind), so both publish the same kinds. ID must be an identifier the
// app set, not one the platform derived. Type is the app view type the node
// stands for, as the producer recorded it (`Burrito.LabeledSwitch`), and only
// when the producer records type names reliably; it is never inferred.
//
// Project returns a new tree and leaves its input alone. A node's ID, Text and
// Type in the result may come from a node the rules folded into it; its Ref
// stays the survivor's own.
package projection

import "strings"

// Kinds the rules distinguish. A producer may use others; they are treated as
// opaque containers or leaves.
const (
	KindRoot       = "root"
	KindGroup      = "group"
	KindText       = "text"
	KindHeading    = "heading"
	KindImage      = "img"
	KindButton     = "button"
	KindLink       = "link"
	KindTab        = "tab"
	KindTabList    = "tablist"
	KindTextbox    = "textbox"
	KindSwitch     = "switch"
	KindSlider     = "slider"
	KindCheckbox   = "checkbox"
	KindRadio      = "radio"
	KindList       = "list"
	KindSection    = "section"
	KindNavigation = "navigation"
	// KindStack is an input kind only: a layout stack the app wrote. It becomes
	// a group or dissolves (see the package comment).
	KindStack = "stack"
)

// kindAliases maps the role names the producers use for the same thing to the
// one kind the projection publishes. `sightmap device` names roles after the
// accessibility element types (tabbar, navbar, image, textfield); lidar names
// them after ARIA (tablist, navigation, img, textbox), which is the vocabulary
// kept.
var kindAliases = map[string]string{
	"application":     KindRoot,
	"other":           KindGroup,
	"generic":         KindGroup,
	"swiftui":         KindGroup, // the plugin's layer for a SwiftUI view with no role of its own
	"statictext":      KindText,
	"image":           KindImage,
	"icon":            KindImage,
	"tabbar":          KindTabList,
	"navbar":          KindNavigation,
	"navigationbar":   KindNavigation,
	"textfield":       KindTextbox,
	"securetextfield": KindTextbox,
	"searchfield":     KindTextbox,
	"textview":        KindTextbox,
	"toggle":          KindSwitch,
	"hstack":          KindStack,
	"vstack":          KindStack,
	"zstack":          KindStack,
	"lazyvstack":      KindStack,
	"lazyhstack":      KindStack,
}

// CanonicalKind returns the projection's kind for a producer's role name.
// Names it does not know pass through, lowercased.
func CanonicalKind(role string) string {
	r := strings.ToLower(role)
	if k, ok := kindAliases[r]; ok {
		return k
	}
	return r
}

// TypeName returns the unqualified name of a recorded app type: the module
// prefix and generic arguments are removed (`Burrito.LabeledSwitch` and
// `Burrito.LabeledSwitch<EmptyView>` are both `LabeledSwitch`). A name with no
// module prefix is returned as is.
func TypeName(recorded string) string {
	t := recorded
	if i := strings.IndexByte(t, '<'); i >= 0 {
		t = t[:i]
	}
	if i := strings.IndexByte(t, '.'); i >= 0 {
		t = t[i+1:]
	}
	return t
}

// Node is a component in the neutral shape both producers convert to.
type Node struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
	Text string `json:"text"`
	// Type is an app view type name (see the package comment). In the result
	// it is unqualified.
	Type string  `json:"type,omitempty"`
	Kids []*Node `json:"kids"`
	// Ref is the producer's own element, carried through untouched: a node
	// that survives keeps its Ref, and a node the rules build from another
	// (a group that becomes its button) takes the Ref of the one it stands for.
	// The package never reads it.
	Ref any `json:"-"`
}

// isControl reports whether kind is something a person operates.
func isControl(kind string) bool {
	switch kind {
	case KindButton, KindTab, KindLink, KindTextbox, KindSwitch, KindSlider, KindCheckbox, KindRadio:
		return true
	}
	return false
}

// Project applies the rules to root and returns the projected tree.
func Project(root *Node) *Node {
	if root == nil {
		return nil
	}
	p := fold(clone(root))
	if p.Kind == splice {
		return &Node{Kind: KindRoot, Kids: p.Kids}
	}
	return p
}

// clone copies the tree in the projection's vocabulary. A node that carries a
// type name has no role of its own: an app view is not a control, so a role a
// producer derived from its name (lidar reads `switch` in LabeledSwitch) is
// dropped, and the node is a group until it folds onto the element it renders.
func clone(n *Node) *Node {
	c := *n
	c.Kind = CanonicalKind(n.Kind)
	if c.Type != "" {
		c.Type = TypeName(c.Type)
		c.Kind = KindGroup
	}
	c.Kids = make([]*Node, 0, len(n.Kids))
	for _, k := range n.Kids {
		if k != nil {
			c.Kids = append(c.Kids, clone(k))
		}
	}
	return &c
}

// splice marks a node that dissolves into its parent, leaving its children.
const splice = "\x00splice"

func isLeaf(n *Node) bool { return len(n.Kids) == 0 }

// fold applies the rules bottom-up. Each rule is local: it looks at a node, its
// children and, for the hand-offs, the one child involved.
func fold(n *Node) *Node {
	var kids []*Node
	for _, k := range n.Kids {
		k = fold(k)
		if k.Kind == splice {
			kids = append(kids, k.Kids...)
		} else {
			kids = append(kids, k)
		}
	}
	// A node whose only content is a layout group holds that group's members
	// itself: the group says nothing its parent doesn't. That holds only if the
	// node survives; scaffolding that will dissolve keeps the group, which then
	// separates its members from the scaffolding's siblings.
	if len(kids) == 1 && isBareGroup(kids[0]) && !isScaffolding(n) {
		kids = kids[0].Kids
	}
	n.Kids = kids

	// A control's icon is part of the control, not a component.
	if isControl(n.Kind) {
		n.Kids = keep(n.Kids, func(k *Node) bool { return !(k.Kind == KindImage && k.ID == "" && isLeaf(k)) })
	}

	// A leaf that repeats an earlier sibling exactly adds nothing: a producer
	// may report one element twice (UIKit's tab bar does). Text is the
	// exception, since two rows can say the same thing ("Free", "Free").
	type key struct{ kind, id, text, typ string }
	seen := map[key]bool{}
	var uniq []*Node
	for _, k := range n.Kids {
		kk := key{k.Kind, k.ID, k.Text, k.Type}
		if seen[kk] && isLeaf(k) && k.Kind != KindText {
			continue
		}
		seen[kk] = true
		uniq = append(uniq, k)
	}
	n.Kids = uniq

	// A layout stack groups what it holds: two or more components make an
	// unnamed group, fewer make nothing.
	if n.Kind == KindStack {
		if len(n.Kids) >= 2 {
			n.Kind = KindGroup
			return n
		}
		return &Node{Kind: splice, Kids: n.Kids}
	}

	// An anonymous text or same-kind leaf that only says what its parent says.
	if n.Kind != KindRoot {
		n.Kids = keep(n.Kids, func(k *Node) bool {
			return !((k.Kind == KindText || k.Kind == n.Kind) && isLeaf(k) && k.ID == "" && k.Text == n.Text)
		})
	}

	// A control whose only content is one anonymous text takes the text.
	if isControl(n.Kind) && n.Text == "" && len(n.Kids) == 1 {
		if k := n.Kids[0]; k.Kind == KindText && isLeaf(k) && k.ID == "" {
			n.Text, n.Kids = k.Text, nil
		}
	}

	// A type name names the element its view renders: a typed group over one
	// node folds onto it, and the node keeps its own kind, id and text. A typed
	// group around several nodes stays, as the container the view is.
	if n.Type != "" && len(n.Kids) == 1 && n.Kids[0].Type == "" {
		c := n.Kids[0]
		c.Type = n.Type
		if c.ID == "" {
			c.ID = n.ID
		}
		if c.Text == "" {
			c.Text = n.Text
		}
		return c
	}

	// An id-only group over one anonymous node hands its id to it.
	if n.Kind == KindGroup && n.ID != "" && n.Text == "" && n.Type == "" && len(n.Kids) == 1 && n.Kids[0].ID == "" && n.Kids[0].Type == "" {
		c := n.Kids[0]
		c.ID = n.ID
		return c
	}

	// A parent and its only child with the same id are one node. (A producer
	// may copy an id up a chain of single-child ancestors; this keeps one.)
	if n.ID != "" && len(n.Kids) == 1 && n.Kids[0].ID == n.ID && !(n.Type != "" && n.Kids[0].Type != "") {
		c := n.Kids[0]
		if c.Text == "" {
			c.Text = n.Text
		}
		if c.Type == "" {
			c.Type = n.Type
		}
		return c
	}

	// A parent and its only child of the same kind with the same (or no) text
	// are one node, unless both carry different ids or types. A typed child
	// doesn't take its parent's text: a view's label is not its parent's.
	if len(n.Kids) == 1 {
		c := n.Kids[0]
		if c.Kind == n.Kind && (c.Text == "" || c.Text == n.Text) && !(n.ID != "" && c.ID != "" && n.ID != c.ID) && !(n.Type != "" && c.Type != "") && !(c.Type != "" && c.Text != n.Text) {
			if c.ID == "" {
				c.ID = n.ID
			}
			if c.Text == "" {
				c.Text = n.Text
			}
			if c.Type == "" {
				c.Type = n.Type
			}
			return c
		}
	}

	// An unnamed group is scaffolding.
	if n.Kind == KindGroup && n.ID == "" && n.Text == "" && n.Type == "" && len(n.Kids) > 0 {
		return &Node{Kind: splice, Kids: n.Kids}
	}

	// A navigation bar is named by its heading, and drops a nested copy of itself.
	if n.Kind == KindNavigation {
		if n.Text == "" {
			for i, k := range n.Kids {
				if k.Kind == KindHeading {
					n.Text = k.Text
					n.Kids = append(append([]*Node{}, n.Kids[:i]...), n.Kids[i+1:]...)
					break
				}
			}
		}
		n.Kids = keep(n.Kids, func(k *Node) bool { return !(k.Kind == KindNavigation && k.Text == n.Text) })
	}

	// A leaf group with an id and text is a text node that carries the id.
	if n.Kind == KindGroup && n.ID != "" && n.Text != "" && isLeaf(n) {
		n.Kind = KindText
	}

	// An id group of identical (or unnamed) buttons is that one button. A
	// button with an id of its own is a control the app named, so it stays.
	if n.Kind == KindGroup && n.ID != "" && len(n.Kids) > 0 {
		all, text := true, ""
		names := map[string]bool{}
		for _, k := range n.Kids {
			if k.Kind != KindButton || !isLeaf(k) || (k.ID != "" && k.ID != n.ID) {
				all = false
				break
			}
			if k.Text != "" {
				names[k.Text] = true
				text = k.Text
			}
		}
		if all && len(names) <= 1 {
			if text == "" {
				text = n.Text
			}
			// The result is the button, so it points at a button: the producer's
			// element for the group may not be the one that takes a tap.
			return &Node{Kind: KindButton, ID: n.ID, Text: text, Type: n.Type, Ref: n.Kids[0].Ref}
		}
	}

	// An unnamed list or section is scaffolding; a lone text keeps its text.
	if (n.Kind == KindList || n.Kind == KindSection) && n.ID == "" {
		switch {
		case len(n.Kids) > 0:
			return &Node{Kind: splice, Kids: n.Kids}
		case n.Text != "":
			return &Node{Kind: KindText, Text: n.Text, Ref: n.Ref}
		default:
			return &Node{Kind: splice}
		}
	}

	// An id group over one control with the same label hands its id to the
	// control, unless the control has an id of its own, which the app set and
	// which wins.
	if n.Kind == KindGroup && n.ID != "" && len(n.Kids) == 1 && isControl(n.Kids[0].Kind) && n.Kids[0].Text == n.Text && n.Kids[0].ID == "" {
		c := n.Kids[0]
		c.ID = n.ID
		if c.Type == "" {
			c.Type = n.Type
		}
		return c
	}

	// An anonymous control wrapping one control is that control.
	if isControl(n.Kind) && n.ID == "" && n.Text == "" && len(n.Kids) == 1 && isControl(n.Kids[0].Kind) {
		return n.Kids[0]
	}

	// An anonymous node over one child of its own kind is that child.
	if n.ID == "" && n.Text == "" && n.Type == "" && len(n.Kids) == 1 && n.Kids[0].Kind == n.Kind {
		return n.Kids[0]
	}

	// A bare group over one child is that child.
	if n.Kind == KindGroup && n.ID == "" && n.Text == "" && n.Type == "" && len(n.Kids) == 1 {
		return n.Kids[0]
	}
	return n
}

// isScaffolding reports whether n dissolves into its parent whatever it holds:
// an unnamed group, list or section.
func isScaffolding(n *Node) bool {
	switch n.Kind {
	case KindGroup:
		return n.ID == "" && n.Text == "" && n.Type == ""
	case KindList, KindSection:
		return n.ID == ""
	}
	return false
}

// isBareGroup reports whether n is a group with nothing of its own: no id,
// text or type, only members.
func isBareGroup(n *Node) bool {
	return n.Kind == KindGroup && n.ID == "" && n.Text == "" && n.Type == "" && len(n.Kids) > 0
}

func keep(nodes []*Node, f func(*Node) bool) []*Node {
	var out []*Node
	for _, n := range nodes {
		if f(n) {
			out = append(out, n)
		}
	}
	return out
}
