package device

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/sightmap/sightmap/go/projection"
)

// burritoDump reads a dump the probe took of Burrito, a fictional ordering
// app, on one of its screens.
func burritoDump(t *testing.T, screen string) *ProbeDump {
	t.Helper()
	b, err := os.ReadFile("testdata/probe/burrito-" + screen + ".json")
	if err != nil {
		t.Fatal(err)
	}
	var rep struct {
		Result ProbeDump `json:"result"`
	}
	if err := json.Unmarshal(b, &rep); err != nil {
		t.Fatal(err)
	}
	return &rep.Result
}

func burritoTree(t *testing.T, screen string) *Tree {
	t.Helper()
	d := burritoDump(t, screen)
	root := ProbeTree(&RawElement{Type: "Application", Label: "Burrito"}, d, d.Meta.Screen)
	if root == nil {
		t.Fatal("no tree")
	}
	return Normalize(&Describe{Screen: d.Meta.Screen, Root: root})
}

// outline renders a tree as one line per node: role, #identifier, "label".
func outline(n *RawElement, depth int, out *[]string) {
	s := strings.Repeat("  ", depth) + strings.ToLower(n.Type)
	if n.Identifier != "" {
		s += "#" + n.Identifier
	}
	if n.Label != "" {
		s += fmt.Sprintf(" %q", n.Label)
	}
	*out = append(*out, s)
	for _, c := range n.Children {
		outline(c, depth+1, out)
	}
}

// findByID returns the first element at or under e with identifier id.
func findByID(e *RawElement, id string) *RawElement {
	if e.Identifier == id {
		return e
	}
	for _, c := range e.Children {
		if f := findByID(c, id); f != nil {
			return f
		}
	}
	return nil
}

// hasLabel reports whether an element below e has the label.
func hasLabel(e *RawElement, label string) bool {
	for _, c := range e.Children {
		if c.Label == label || hasLabel(c, label) {
			return true
		}
	}
	return false
}

func TestProbeTreeBurrito(t *testing.T) {
	for _, screen := range []string{"01-signin", "02-menu", "03-orders", "04-account", "05-cart"} {
		d := burritoDump(t, screen)
		root := ProbeTree(&RawElement{Type: "Application", Label: "Burrito"}, d, d.Meta.Screen)
		var lines []string
		outline(root, 0, &lines)
		got := strings.Join(lines, "\n")
		if len(lines) == 0 {
			t.Errorf("%s: empty tree", screen)
		}
		for _, bad := range []string{"AdditionalDimmingOverlay", "#🌯 Burrito Co."} {
			if strings.Contains(got, bad) {
				t.Errorf("%s: tree has %q:\n%s", screen, bad, got)
			}
		}
	}
}

// TestProbeTreeBurritoMenu pins the menu: the app's own container ids
// (`menu.list`, `menu.card.*`), which the out-of-process tree cannot see, come
// with it; UIKit's duplicate tab bar, its dimming views and its navigation
// bar's title-derived id do not.
func TestProbeTreeBurritoMenu(t *testing.T) {
	d := burritoDump(t, "02-menu")
	root := ProbeTree(&RawElement{Type: "Application", Label: "Burrito"}, d, d.Meta.Screen)
	var lines []string
	outline(root, 0, &lines)
	got := strings.Join(lines, "\n")
	for _, want := range []string{"group#menu.list", "group#menu.card.classic-burrito", "button#menu.tab.all", "button#menu.cart", "button#tab.menu"} {
		if !strings.Contains(got, want) {
			t.Errorf("tree has no %q:\n%s", want, got)
		}
	}
	// The cards are inside the list, and a card holds its own texts: that
	// nesting is what the change is for, and a flat Contains check can't see it.
	list := findByID(root, "menu.list")
	if list == nil {
		t.Fatalf("no menu.list:\n%s", got)
	}
	var cards []*RawElement
	var collect func(e *RawElement)
	collect = func(e *RawElement) {
		if strings.HasPrefix(e.Identifier, "menu.card.") {
			cards = append(cards, e)
		}
		for _, c := range e.Children {
			collect(c)
		}
	}
	collect(list)
	if len(cards) != 6 {
		t.Errorf("menu.list holds %d cards, want 6:\n%s", len(cards), got)
	}
	if burrito := findByID(list, "menu.card.classic-burrito"); burrito == nil || !hasLabel(burrito, "Classic Burrito") {
		t.Errorf("the Classic Burrito card does not hold its own text:\n%s", got)
	}
	for _, bad := range []string{"AdditionalDimmingOverlay", "#🌯 Burrito Co."} {
		if strings.Contains(got, bad) {
			t.Errorf("tree has %q:\n%s", bad, got)
		}
	}
	if n := strings.Count(got, "button#tab.menu"); n != 1 {
		t.Errorf("tab.menu appears %d times, want 1", n)
	}
}

// TestIsSecure covers each form a password field arrives in: the helper's
// element type, the accessibility role, or only the subrole.
func TestIsSecure(t *testing.T) {
	for _, c := range []struct {
		name string
		raw  RawElement
		want bool
	}{
		{"type", RawElement{Type: "SecureTextField"}, true},
		{"XCUI type", RawElement{Type: "XCUIElementTypeSecureTextField"}, true},
		{"role, no type", RawElement{Role: "AXSecureTextField"}, true},
		{"subrole, no type", RawElement{Role: "AXTextField", Subrole: "AXSecureTextField"}, true},
		{"plain field", RawElement{Type: "TextField"}, false},
		{"search field", RawElement{Role: "AXTextField", Subrole: "AXSearchField"}, false},
	} {
		if got := isSecure(&c.raw); got != c.want {
			t.Errorf("%s: isSecure = %v, want %v", c.name, got, c.want)
		}
	}
}

// TestProbeTreeFeedsNormalize checks the elements Normalize reads: a switch is a
// switch, a tab a tab, and the password field is a textbox that stays secure.
func TestProbeTreeFeedsNormalize(t *testing.T) {
	tr := burritoTree(t, "01-signin")
	var tags []string
	for _, n := range tr.Nodes {
		tags = append(tags, n.Element.Tag+"#"+n.Element.Id)
		switch n.Element.Id {
		case "signin.password":
			if !tr.Secure(n) {
				t.Errorf("the password field is not secure")
			}
		case "signin.email":
			if tr.Secure(n) {
				t.Errorf("the email field is secure")
			}
		}
	}
	if !strings.Contains(strings.Join(tags, " "), "textbox#signin.password") {
		t.Errorf("no password field: %v", tags)
	}
	acct := burritoTree(t, "04-account")
	sw := 0
	for _, n := range acct.Nodes {
		if n.Element.Tag == "switch" {
			sw++
		}
	}
	if sw != 2 {
		t.Errorf("account has %d switches, want 2", sw)
	}
}

// TestProbeTreeMatchesLidar compares, per Burrito screen, the identifying nodes
// (identifier, else label) of the tree device builds from the probe with those of
// the tree lidar builds from a Fullstory capture of the same screen, after the
// same projection. Whatever differs is listed, with its reason; anything else
// fails.
func TestProbeTreeMatchesLidar(t *testing.T) {
	// Differences in what each side can see, not in the rules.
	known := map[string][]string{
		"02-menu": {
			"device only: text:Three soft corn tortillas with sofritas, roasted chili-corn salsa, fresh guacamole, and shredded cheese.",
			"lidar only: text:Three soft corn tortillas with sofritas, roasted chili-corn salsa, fresh guacamole, and shredded ...", // the capture cuts a long text
			"lidar only: id:🌯 Burrito Co.", // UIKit's id for the navigation bar, which lidar's collapse moved onto a wrapper
			"lidar only: text:Cart",        // a wrapper lidar names after its bar item
		},
		"05-cart": {
			"lidar only: id:🌯 Burrito Co.",    // UIKit's id for the navigation bar
			"lidar only: text:🌯 Burrito Co.",  // the back button: "Back" in the capture, the previous title in the tree
			"lidar only: id:chevron.backward", // the back button's image, which accessibility hides
			"lidar only: id:cart.checkout",    // a disabled button the capture also reports as a text
		},
	}
	for _, screen := range []string{"01-signin", "02-menu", "03-orders", "04-account", "05-cart"} {
		t.Run(screen, func(t *testing.T) {
			d := burritoDump(t, screen)
			root := ProbeTree(&RawElement{Type: "Application", Label: "Burrito"}, d, d.Meta.Screen)
			dev := map[string]int{}
			var walk func(e *RawElement)
			walk = func(e *RawElement) {
				switch {
				case e.Identifier != "":
					dev["id:"+e.Identifier]++
				case e.Label != "":
					dev["text:"+e.Label]++
				}
				for _, c := range e.Children {
					walk(c)
				}
			}
			for _, c := range root.Children {
				walk(c)
			}
			lid := map[string]int{}
			b, err := os.ReadFile("../projection/testdata/burrito/" + screen + ".lidar.out.json")
			if err != nil {
				t.Fatal(err)
			}
			var lt projectionNode
			if err := json.Unmarshal(b, &lt); err != nil {
				t.Fatal(err)
			}
			var lw func(n *projectionNode)
			lw = func(n *projectionNode) {
				switch {
				// UIKit names a navigation bar after its title; the lidar adapter, which
				// does not exist yet, will drop that id as device's adapter does.
				case n.Kind == projection.KindNavigation && n.Text != "":
					lid["text:"+n.Text]++
				case n.ID != "":
					lid["id:"+n.ID]++
				case n.Text != "":
					lid["text:"+n.Text]++
				}
				for _, k := range n.Kids {
					lw(k)
				}
			}
			for _, k := range lt.Kids {
				lw(k)
			}
			want := map[string]bool{}
			for _, k := range known[screen] {
				want[k] = true
			}
			var diffs []string
			for k, n := range dev {
				if n > lid[k] {
					diffs = append(diffs, "device only: "+k)
				}
			}
			for k, n := range lid {
				if n > dev[k] {
					diffs = append(diffs, "lidar only: "+k)
				}
			}
			for _, d := range diffs {
				if !want[d] {
					t.Errorf("unexplained: %q", d)
				}
			}
			t.Logf("%d device, %d lidar, %d differences", len(dev), len(lid), len(diffs))
		})
	}
}

type projectionNode struct {
	Kind string            `json:"kind"`
	ID   string            `json:"id"`
	Text string            `json:"text"`
	Kids []*projectionNode `json:"kids"`
}

// Two overlapping siblings with different identifiers are distinct elements;
// UIKit's duplicated tab button (one copy carries the id) is one.
func TestProbeTreeDedupeKeepsDistinctOverlaps(t *testing.T) {
	f := [4]float64{0, 0, 100, 100}
	n := func(id string, kids ...*projection.Node) *projection.Node {
		return &projection.Node{Kind: projection.KindGroup, ID: id, Kids: kids, Ref: &ProbeAX{F: f}}
	}
	txt := func(s string) *projection.Node {
		return &projection.Node{Kind: projection.KindText, Text: s, Ref: &ProbeAX{F: f}}
	}
	if got := dedupe([]*projection.Node{n("a", txt("x")), n("b", txt("y"))}); len(got) != 2 {
		t.Errorf("distinct ids and contents collapsed: %d nodes", len(got))
	}
	if got := dedupe([]*projection.Node{n("a"), n("b")}); len(got) != 2 {
		t.Errorf("distinct ids collapsed: %d nodes", len(got))
	}
	if got := dedupe([]*projection.Node{n("", txt("x")), n("tab.menu", txt("x"))}); len(got) != 1 || got[0].ID != "tab.menu" {
		t.Errorf("a duplicated tab button did not collapse onto the copy with the id: %+v", got)
	}
}

// A probe-built tree has no scroll roles; an untargeted scroll still swipes
// the list the out-of-process tree reported.
func TestProbeTreeKeepsScrollRegion(t *testing.T) {
	d := burritoDump(t, "02-menu")
	plain := &RawElement{Type: "Application", Frame: Frame{W: 402, H: 874}, Children: []*RawElement{
		{Type: "CollectionView", Identifier: "menu.list", Frame: Frame{X: 0, Y: 222, W: 402, H: 652}},
	}}
	desc := &Describe{Screen: d.Meta.Screen, Root: plain}
	desc.Scrollers = scrollers(desc.Root)
	desc.Root = ProbeTree(plain, d, d.Meta.Screen)
	got := Normalize(desc).scrollRegion()
	if got != (rect{0, 222, 402, 652}) {
		t.Errorf("scroll region = %+v, want the menu list", got)
	}
}

// The keyboard belongs to another process, so the probe's tree never has it.
// applyProbe keeps the out-of-process keyboard, so a tap under it is refused.
func TestProbeTreeKeepsTheKeyboard(t *testing.T) {
	d := loadDescribe(t, "describe-rn-keyboard")
	kbs := keyboards(d.Root)
	if len(kbs) != 1 {
		t.Fatalf("keyboards in the fixture = %d, want 1", len(kbs))
	}
	dump := burritoDump(t, "01-signin")
	root := ProbeTree(d.Root, dump, dump.Meta.Screen)
	root.Children = append(root.Children, kbs...)
	tr := Normalize(&Describe{Screen: dump.Meta.Screen, Root: root})
	n := 0
	for _, x := range tr.Nodes {
		if x.Role == "keyboard" {
			n++
		}
	}
	if n != 1 {
		t.Errorf("keyboard nodes after the probe tree replaced the plain one = %d, want 1", n)
	}
}
