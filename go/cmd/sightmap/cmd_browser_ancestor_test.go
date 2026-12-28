package main

import (
	"reflect"
	"testing"

	"github.com/sightmap/sightmap/go/compquery"
	"github.com/sightmap/sightmap/go/sightmap"
)

// A `Component.property` field reads a property of the nearest enclosing
// component of that name, so the matches of a deeper component (an icon in a
// row) say which row they are in: what lets a recorder sample every icon once
// and a recognizer pick the ones under the row a signal bound.
func TestAncestorFields(t *testing.T) {
	icon := func(id string) *sightmap.ComponentNode { return &sightmap.ComponentNode{Id: id, IsVisible: true} }
	i1, i2, i3 := icon("11"), icon("21"), icon("31")
	chip := &sightmap.ComponentNode{Id: "20", Children: []*sightmap.ComponentNode{i2}}
	row1 := &sightmap.ComponentNode{Id: "10", Children: []*sightmap.ComponentNode{i1}}
	row2 := &sightmap.ComponentNode{Id: "2", Children: []*sightmap.ComponentNode{chip}}
	// A row nested in another row's peek: the nearest one answers.
	inner := &sightmap.ComponentNode{Id: "30", Children: []*sightmap.ComponentNode{i3}}
	outer := &sightmap.ComponentNode{Id: "3", Children: []*sightmap.ComponentNode{inner}}
	root := &sightmap.ComponentNode{Id: "1", Children: []*sightmap.ComponentNode{row1, row2, outer}}
	m := func(name string) *sightmap.ComponentMatch { return &sightmap.ComponentMatch{Name: name} }
	ex := &extraction{page: &matchedPage{
		root: root,
		matches: map[*sightmap.ComponentNode]*sightmap.ComponentMatch{
			row1: m("Row"), row2: m("Row"), outer: m("Row"), inner: m("Row"),
			chip: m("Chip"), i1: m("Icon"), i2: m("Icon"), i3: m("Icon"),
		},
		props: map[string]map[string]string{
			"10": {"group": "todo", "id": "r1"},
			"2":  {"group": "done", "id": "r2"},
			"20": {"property": "status"},
			"3":  {"group": "outer"},
			"30": {"group": "inner"},
		},
	}}
	q, err := compquery.ParseQuery("Icon")
	if err != nil {
		t.Fatal(err)
	}
	st := ex.state(q)
	if len(st.Nodes) != 3 {
		t.Fatalf("matched %d icons", len(st.Nodes))
	}
	got := func(n componentState, f string) string {
		v, ok := field(n, f)
		if !ok {
			return "(absent)"
		}
		return v
	}
	if g := got(st.Nodes[0], "Row.group"); g != "todo" {
		t.Errorf("icon in row 1: Row.group = %q", g)
	}
	// Two levels up, with a chip in between that has no such property.
	if g := got(st.Nodes[1], "Row.group"); g != "done" {
		t.Errorf("icon in a chip in row 2: Row.group = %q", g)
	}
	if g := got(st.Nodes[1], "Chip.property"); g != "status" {
		t.Errorf("Chip.property = %q", g)
	}
	if g := got(st.Nodes[2], "Row.group"); g != "inner" {
		t.Errorf("the nearest row answers: %q", g)
	}
	// An ancestor that isn't there, a property it doesn't have and a name that
	// isn't a component name are absent, not empty.
	for _, f := range []string{"Chip.group", "Missing.group", "Row.nope", "text.x", "style:color.x", ".group", "Row."} {
		if g := got(st.Nodes[0], f); g != "(absent)" {
			t.Errorf("%s = %q, want absent", f, g)
		}
	}
	if g := got(st.Nodes[0], "visible"); g != "true" {
		t.Errorf("a plain field still reads the node: %q", g)
	}
	row := watchRow(st.Nodes[1], []string{"Row.group", "Row.id"})
	if want := map[string]string{"Row.group": "done", "Row.id": "r2"}; !reflect.DeepEqual(row, want) {
		t.Errorf("watch row = %v", row)
	}
	// A query's own ancestor part and the field agree on which row a match is in,
	// for rows that are not nested.
	q2, _ := compquery.ParseQuery("Row[group=done] Icon")
	if n := ex.state(q2).Nodes; len(n) != 1 || got(n[0], "Row.id") != "r2" {
		t.Errorf("Row[group=done] Icon: %+v", n)
	}
	// With nested rows they differ, by design: the field is the nearest Row, the
	// query's ancestor part matches any enclosing Row. The icon in `inner` reads
	// Row.group = inner and is also matched by Row[group=outer] Icon.
	q3, _ := compquery.ParseQuery("Row[group=outer] Icon")
	if n := ex.state(q3).Nodes; len(n) != 1 || got(n[0], "Row.group") != "inner" {
		t.Errorf("Row[group=outer] Icon: %+v", n)
	}
}

// The corpus allows lowercase component names, and a query matches them
// (`row Icon`), so `row.group` is an ancestor field too, not an absent field.
func TestAncestorFieldsLowercaseNames(t *testing.T) {
	icon := &sightmap.ComponentNode{Id: "11", IsVisible: true}
	row := &sightmap.ComponentNode{Id: "10", Children: []*sightmap.ComponentNode{icon}}
	root := &sightmap.ComponentNode{Id: "1", Children: []*sightmap.ComponentNode{row}}
	ex := &extraction{page: &matchedPage{
		root: root,
		matches: map[*sightmap.ComponentNode]*sightmap.ComponentMatch{
			row: {Name: "row"}, icon: {Name: "icon"},
		},
		props: map[string]map[string]string{"10": {"group": "todo"}},
	}}
	q, err := compquery.ParseQuery("row icon")
	if err != nil {
		t.Fatal(err)
	}
	nodes := ex.state(q).Nodes
	if len(nodes) != 1 {
		t.Fatalf("row icon matched %d", len(nodes))
	}
	if v, ok := field(nodes[0], "row.group"); !ok || v != "todo" {
		t.Errorf("row.group = %q, %v", v, ok)
	}
	if v, ok := field(nodes[0], "Row.group"); ok {
		t.Errorf("Row.group = %q, but component names are case-sensitive", v)
	}
	if row := watchRow(nodes[0], []string{"row.group"}); !reflect.DeepEqual(row, map[string]string{"row.group": "todo"}) {
		t.Errorf("watch row = %v", row)
	}
}

// The chain stops at a child frame's document, as a query's does.
func TestAncestorsStopAtAFrame(t *testing.T) {
	leaf := &sightmap.ComponentNode{Id: "3"}
	doc := &sightmap.ComponentNode{Id: "2", FrameURL: "http://x/frame", Children: []*sightmap.ComponentNode{leaf}}
	host := &sightmap.ComponentNode{Id: "1", Children: []*sightmap.ComponentNode{doc}}
	p := &matchedPage{
		root: host,
		matches: map[*sightmap.ComponentNode]*sightmap.ComponentMatch{
			host: {Name: "Host"}, doc: {Name: "FrameDoc"}, leaf: {Name: "Leaf"},
		},
		props: map[string]map[string]string{},
	}
	var names []string
	for _, a := range p.ancestorsOf(leaf) {
		names = append(names, a.Component)
	}
	if !reflect.DeepEqual(names, []string{"FrameDoc"}) {
		t.Errorf("ancestors = %v, want only the frame's document", names)
	}
}

// `expect --prop Component.property=VALUE` judges every match by the property
// of its nearest enclosing component of that name, through the same predicates
// as any other --prop: an absent ancestor or property reads as absent.
func TestPropConditionAncestorField(t *testing.T) {
	icon := componentState{
		Component: "Icon",
		Ancestors: []ancestorState{
			{Component: "Row", Props: map[string]string{"group": "todo", "rank": "3"}},
			{Component: "row_item", Props: map[string]string{"kind": "plain"}},
		},
	}
	st := &pageState{Nodes: []componentState{icon}}
	for _, tc := range []struct {
		spec string
		want bool
	}{
		{"Row.group=todo", true},
		{"Row.group=done", false},
		{"Row.group!=done", true},
		{"Row.group^=to", true},
		{"Row.rank>=3", true},
		{"Row.rank>3", false},
		{"Row.nope=", true},   // absent
		{"Row.group!=", true}, // present
		{"Missing.group=todo", false},
		{"Missing.group!=todo", true},
		{"row_item.kind=plain", true},
	} {
		t.Run(tc.spec, func(t *testing.T) {
			cond, err := propCondition("Icon", tc.spec)
			if err != nil {
				t.Fatal(err)
			}
			if got := cond.ok(st); got != tc.want {
				t.Errorf("--prop %s = %v, want %v", tc.spec, got, tc.want)
			}
		})
	}
}
