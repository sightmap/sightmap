package main

import (
	"strings"
	"testing"

	"github.com/sightmap/sightmap/go/compquery"
	"github.com/sightmap/sightmap/go/sightmap"
)

// A query's predicates read the corpus's properties and, for a name the corpus does not
// declare, what the page shows of the component: visible, text, focused, the box.
func TestQueryPropsBuiltins(t *testing.T) {
	shown := &sightmap.ComponentNode{Id: "1", Text: "Saved at 10:04", IsVisible: true, Bounds: &sightmap.Bounds{X: 10, Y: 20, Width: 320, Height: 40}}
	hidden := &sightmap.ComponentNode{Id: "2", Text: "Gone", IsVisible: false}
	own := &sightmap.ComponentNode{Id: "3", IsVisible: true}
	root := &sightmap.ComponentNode{Id: "0", Children: []*sightmap.ComponentNode{shown, hidden, own}}
	matches := map[*sightmap.ComponentNode]*sightmap.ComponentMatch{
		shown:  {Name: "Hint"},
		hidden: {Name: "Hint"},
		// The corpus declares its own `focused` on this one: it keeps its meaning.
		own: {Name: "Hint", Properties: []sightmap.PropertyValue{{Name: "focused", Value: "corpus"}}},
	}
	p := &matchedPage{root: root, matches: matches, props: queryPropertyValues(matches)}

	find := func(q string, focusID string) []string {
		t.Helper()
		parsed, err := compquery.ParseQuery(q)
		if err != nil {
			t.Fatalf("%s: %v", q, err)
		}
		var ids []string
		for _, n := range compquery.FindCandidates(root, matches, p.queryProps(focusID, parsed), parsed) {
			ids = append(ids, n.Id)
		}
		return ids
	}
	for _, c := range []struct {
		query, focus string
		want         string
	}{
		{"Hint", "", "1 2 3"},
		{"Hint[visible=true]", "", "1 3"},
		{"Hint[visible=false]", "", "2"},
		{"Hint[text*=Saved]", "", "1"},
		{"Hint[text=Gone]", "", "2"},
		{"Hint[width>=300]", "", "1"},
		{"Hint[width<300]", "", ""},
		{"Hint[left=10][top=20][right=330][bottom=60]", "", "1"},
		{"Hint[focused=true]", "1", "1"},
		{"Hint[focused=true]", "", ""},
		{"Hint[focused=corpus]", "1", "3"}, // the corpus's own value wins
		{`Hint[text=""]`, "", "3"},         // a node with no text reads as empty
		{`Hint[nope=""]`, "", "1 2 3"},     // so does a property nothing has
		{`Hint[nope!=""]`, "", ""},
	} {
		if got := strings.Join(find(c.query, c.focus), " "); got != c.want {
			t.Errorf("%s (focus %q) matched %q, want %q", c.query, c.focus, got, c.want)
		}
	}
	// With no built-in in the query, the corpus's map is used as it is.
	q, _ := compquery.ParseQuery("Hint[focused=corpus]")
	if got := p.queryProps("", q); len(got) == 0 || got["3"]["focused"] != "corpus" {
		t.Errorf("queryProps = %v", got)
	}
	if noBuiltin, _ := compquery.ParseQuery("Hint[title=a]"); len(p.queryProps("", noBuiltin)) != len(p.props) {
		t.Error("a query with no built-in predicate rebuilt the property map")
	}
}
