// What a component-query predicate can read beyond the corpus's own properties.
//
// A query is the one predicate language the browser commands share: `click`, `get`,
// `expect` and the rest all resolve `Row[state=done][visible=true]` the same way, so a
// condition is written in the query and not in a flag of one command. The corpus's
// properties are what the matcher extracted; a name the corpus does not declare falls
// back to what the page itself shows for the component (builtinFields), the same values
// `get --props` prints. The corpus wins, so an app whose rows carry their own `focused`
// keeps its meaning.
package main

import (
	"slices"

	"github.com/sightmap/sightmap/go/compquery"
	"github.com/sightmap/sightmap/go/sightmap"
)

// builtinFields are the page-derived names a predicate may use: text, visible, focused,
// value (the live value of the control a component is or holds) and the box in viewport
// CSS pixels. Computed style and a property of an enclosing component are read with
// `get --props` (style:NAME, Row.group); a query reaches an ancestor with a chain
// (`Row[group=todo] Icon`).
var builtinFields = map[string]bool{
	"text": true, "visible": true, "focused": true, "value": true,
	"x": true, "left": true, "y": true, "top": true, "width": true, "height": true, "right": true, "bottom": true,
}

// builtinsIn is the set of built-in names the queries' predicates mention.
func builtinsIn(qs ...*compquery.Query) map[string]bool {
	var out map[string]bool
	for _, q := range qs {
		if q == nil {
			continue
		}
		for _, part := range q.Parts {
			for _, pr := range part.Preds {
				if builtinFields[pr.Prop] {
					if out == nil {
						out = map[string]bool{}
					}
					out[pr.Prop] = true
				}
			}
		}
	}
	return out
}

// queryProps is the property map the query engine reads for qs: the matched nodes'
// corpus properties, plus, for each built-in name a predicate mentions and the corpus
// does not declare on that node, the page's value. Without a built-in in the queries it
// is the corpus properties as they are. focusID is the data-sightmap-id holding focus
// ("" when nothing does, or when no query asks for `focused`).
func (p *matchedPage) queryProps(focusID string, qs ...*compquery.Query) map[string]map[string]string {
	names := builtinsIn(qs...)
	if len(names) == 0 {
		return p.props
	}
	out := make(map[string]map[string]string, len(p.matches))
	for n, m := range p.matches {
		if m == nil {
			continue
		}
		cs := p.nodeState(n, focusID)
		merged := make(map[string]string, len(cs.Props)+len(names))
		for k, v := range cs.Props {
			merged[k] = v
		}
		for name := range names {
			if _, declared := merged[name]; declared {
				continue
			}
			if v, ok := field(cs, name); ok {
				merged[name] = v
			}
		}
		out[n.Id] = merged
	}
	return out
}

// nodeState is a matched node as `get` and `expect` read it, without its ancestors:
// its properties, text, visibility, box, live value and whether it holds focus.
func (p *matchedPage) nodeState(n *sightmap.ComponentNode, focusID string) componentState {
	cs := componentState{id: n.Id, Props: p.props[n.Id], Text: n.Text, Visible: n.IsVisible, Box: n.Bounds}
	if m := p.matches[n]; m != nil {
		cs.Component = m.Name
		cs.DeclaresValue = slices.Contains(m.Declared, "value")
	}
	cs.Value, cs.HasValue = readValue(n, p.privacyOf)
	cs.Focused = focusID != "" && containsID(n, focusID)
	return cs
}
