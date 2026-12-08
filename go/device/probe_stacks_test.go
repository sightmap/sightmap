package device

import (
	"compress/gzip"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/sightmap/sightmap/go/projection"
)

// graphDump reads a Burrito dump that keeps its view graphs (trimmed to the
// properties the device reads), taken on the build whose lidar captures the
// groupings below were checked against.
func graphDump(t *testing.T, screen string) *ProbeDump {
	t.Helper()
	f, err := os.Open("testdata/probe/graph/burrito-" + screen + ".json.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	var rep struct {
		Result ProbeDump `json:"result"`
	}
	if err := json.NewDecoder(r).Decode(&rep); err != nil {
		t.Fatal(err)
	}
	return &rep.Result
}

// TestProbeTreeGroupsByStacks pins the groupings the view graph's stacks give
// the flat accessibility tree: a label with the control it heads, a row of
// options, a stepper with its button. Each is a group in lidar's tree of the
// same screen too (checked by hand against captures of the same build).
func TestProbeTreeGroupsByStacks(t *testing.T) {
	cases := []struct {
		screen string
		want   string // an excerpt of the outline, indentation and all
	}{
		// The spice row: its title, then the three choices as a row of their own.
		{"05-account", `  group
    statictext "Spice level"
    group
      button#account.spice.mild "Mild"
      button#account.spice.medium "Medium"
      button#account.spice.hot "Hot"`},
		// An option group on the item screen: its heading and its row of choices.
		{"03-item", `    group
      statictext "Rice"
      group
        button#item.option.rice.white "white"
        button#item.option.rice.brown "brown"
        button#item.option.rice.none "none"`},
		// The quantity stepper beside the add button.
		{"03-item", `  group
    group
      button#item.qty.decrement "Decrease quantity"
      statictext#item.qty.value "1"
      button#item.qty.increment "Increase quantity"
    button#item.addToCart "Add to cart · $11.50"`},
		// A cart line keeps its id and nests its own rows.
		{"04-cart", `    group#cart.line.chicken-bowl
      group
        group
          group
            statictext "Chicken Burrito Bowl"`},
		// Containers the app marked keep their place: the cards stay in the list.
		{"02-menu", `    group#menu.list
      group#menu.card.classic-burrito
        statictext#menu.card.name "Classic Burrito"`},
	}
	for _, c := range cases {
		d := graphDump(t, c.screen)
		root := ProbeTree(&RawElement{Type: "Application", Label: "Burrito"}, d, d.Meta.Screen)
		var lines []string
		outline(root, 0, &lines)
		got := strings.Join(lines, "\n")
		if !strings.Contains(got, c.want) {
			t.Errorf("%s: tree has no\n%s\n\ngot:\n%s", c.screen, c.want, got)
		}
	}
}

// An identifier the graph shows more than once (a delete button in every row)
// cannot say which row's stack holds its element, so it stays put rather than
// one row's group taking another row's button.
func TestGroupByStacksRepeatedIDsStayPut(t *testing.T) {
	ax := func(kind, id, text string) *projection.Node {
		return &projection.Node{Kind: kind, ID: id, Text: text, Ref: &ProbeAX{F: [4]float64{0, 0, 10, 10}}}
	}
	row := func(title string) stackKeys { return stackKeys{"text:" + title: true, "id:delete": true} }
	stacks := []stackKeys{row("T1"), row("T2")}
	ambiguous := map[string]bool{"id:delete": true}
	kids := []*projection.Node{ax("text", "", "T1"), ax("button", "delete", ""), ax("text", "", "T2"), ax("button", "delete", "")}
	for _, k := range groupByStacks(kids, stacks, ambiguous) {
		if k.Kind == projection.KindStack {
			t.Errorf("a repeated id formed a group: %d members", len(k.Kids))
		}
	}
}

// TestProbeTreeIgnoresPluginWrappers checks that a build instrumented by a
// session-capture SDK's SwiftUI plugin, which wraps every app view and control
// in views of its own, gives the same tree as the plain build: the wrappers are
// neither stacks nor accessible, so nothing of them shows.
func TestProbeTreeIgnoresPluginWrappers(t *testing.T) {
	for _, screen := range []string{"03-item", "05-account"} {
		var trees [2]string
		for i, name := range []string{screen, "plugin-" + screen} {
			d := graphDump(t, name)
			var lines []string
			outline(ProbeTree(&RawElement{Type: "Application", Label: "Burrito"}, d, d.Meta.Screen), 0, &lines)
			trees[i] = strings.Join(lines, "\n")
		}
		if trees[0] != trees[1] {
			t.Errorf("%s: the plugin build's tree differs\nplain:\n%s\n\nplugin:\n%s", screen, trees[0], trees[1])
		}
	}
}

// A label more than one stack shows ("none" is a choice in three option
// groups) cannot say which stack holds its element, so the element stays put
// rather than joining the wrong group.
func TestProbeTreeAmbiguousLabelsStayPut(t *testing.T) {
	d := graphDump(t, "03-item")
	_, ambiguous := graphStacks(d)
	if !ambiguous["text:none"] {
		t.Fatalf("\"none\" should be ambiguous: %v", ambiguous)
	}
	root := ProbeTree(&RawElement{Type: "Application"}, d, d.Meta.Screen)
	// Each "none" button carries its own id, so it still joins its own group.
	for _, group := range []string{"rice", "beans", "salsa", "extras"} {
		if findByID(root, "item.option."+group+".none") == nil {
			t.Errorf("item.option.%s.none is missing", group)
		}
	}
}
