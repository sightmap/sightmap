package sightmap

// ComponentDef is a single flattened sightmap component definition.
// Hierarchical YAML selectors should be pre-flattened by the caller into
// compound descendant selectors before compiling into match queries.
type ComponentDef struct {
	// ID is the component declaration's identity across versions of the
	// sightmap (SEP-0020). "" when it declares none. A $ref expansion copies its
	// definition, so every placement of a definition carries the definition's ID;
	// the id of the $ref entry itself is RefID.
	ID string `json:"id,omitempty"`
	// RefID is the id of the $ref entry this component was expanded from, set
	// on the root of an expansion only. "" otherwise.
	RefID string `json:"refId,omitempty"`
	Name  string `json:"name"`
	// Selectors are the flattened selectors that match this component anywhere in
	// the document: each ancestor's selector alternatives prefixed onto the
	// component's own, joined by a descendant combinator.
	Selectors []string `json:"selectors"`
	// LocalSelectors are the component's own selector alternatives as authored,
	// before any ancestor's are prefixed: the part that selects it within its
	// parent's subtree. Set by the loader; empty in a corpus built another way, in
	// which case ResolveComponentRead derives it from the parent's Selectors.
	LocalSelectors []string `json:"localSelectors,omitempty"`
	Source         string   `json:"source,omitempty"`
	Memory         []string `json:"memory,omitempty"`
	Tags           []string `json:"tags,omitempty"`
	// Watch asks a capture consumer to report this component's visibility lifecycle even
	// when it is never interacted with. Applies to this component only, never its
	// children. See SEP-0015.
	Watch bool `json:"watch,omitempty"`
	// Privacy is the authored capture directive: "" (undeclared), "block", "mask" or
	// "unmask". It applies to the matched element and its subtree, and the nearest
	// enclosing declaration wins. Undeclared means the corpus says nothing, not "capture
	// this". See SEP-0009.
	Privacy     string                 `json:"privacy,omitempty"`
	Properties  []ComponentPropertyDef `json:"properties,omitempty"`
	ParentChain []string               `json:"parentChain,omitempty"` // ancestor component names, root-first
	Stability   string                 `json:"stability,omitempty"`   // "" (default), "uncertain", or "unstable"
	// Origin identifies the global definition this def was instantiated from: its
	// address within that global, NUL-joined. The root global and every $ref
	// expansion of it are separate ComponentDefs with the same Origin, because
	// flattening deep-copies the global at each reference site. Empty for
	// components authored inline in a view.
	Origin string `json:"-"`
}

// ComponentPropertyDef describes a value extracted from a matched component,
// resolved over the component tree (SEP-0010).
type ComponentPropertyDef struct {
	ID      string  `json:"id,omitempty"` // SEP-0020
	Name    string  `json:"name"`
	Extract Extract `json:"extract"` // SEP-0017; From is one of ComponentExtractSources
}

// ComponentMatch records which component definition matched a node, and carries
// its resolved property values (Properties, in the definition's order; nil
// unless the component declares properties that resolved).
type ComponentMatch struct {
	Name string
	// ID and RefID are the matched definition's SEP-0020 ids (see ComponentDef);
	// "" when the sightmap declares none.
	ID     string
	RefID  string
	Memory []string
	Tags   []string
	// Privacy is the node's effective capture directive (SEP-0009), resolved
	// from every matching component, whichever names the node: "block", "mask",
	// "unmask", or "" when none applies.
	Privacy string
	// Watched names every watched component (SEP-0015) whose selector matches
	// the node, sorted, whichever component names it. One entry per matching
	// component definition, so a name appears twice when two distinct
	// components share it (names are unique only per parent). Watch never
	// inherits.
	Watched []string
	// Watch reports whether Watched is non-empty.
	Watch      bool
	Properties []PropertyValue
	// Declared names every property the matched definition declares, in
	// declaration order, whether or not it resolved. Properties and Withheld
	// say what became of each; this says what the corpus claims, so a consumer
	// can tell a declared name that resolved to nothing from one never declared.
	Declared []string
	// Withheld names the declared properties that privacy withheld (SEP-0009),
	// in declaration order. Like an unresolved one, a withheld property is absent
	// from Properties. This tells the two apart for corpus tooling; what a
	// capture consumer surfaces must not.
	Withheld []string
}

// Property returns the extracted value named name, if present.
func (m *ComponentMatch) Property(name string) (PropertyValue, bool) {
	for _, p := range m.Properties {
		if p.Name == name {
			return p, true
		}
	}
	return PropertyValue{}, false
}

// Conflict records a DOM node directly matched by more than one DISTINCT
// component DEFINITION. Component matching is first-match-wins, so only the
// first actually claims the node; the rest are silently dropped. Entries are in
// first-seen (definition) order.
type Conflict struct {
	Node  *ComponentNode
	Names []string
	// Defs are the definitions that claimed the node, index-aligned with Names.
	//
	// Names alone cannot identify a claimant: a component name is unique only
	// WITHIN ITS PARENT, so a genuine conflict may legitimately list the same name
	// twice — two definitions at different points in the tree whose selectors both
	// reach one node. Consumers that need to tell claimants apart (to report them,
	// or to decide which is over-broad) must use Defs.
	Defs []*ComponentDef
}
