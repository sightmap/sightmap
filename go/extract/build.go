package extract

import (
	"fmt"
	"strings"

	"github.com/sightmap/sightmap/go/sightmap"
)

// BuildTree runs the full post-probe pipeline:
//  1. Build BackendNodeID → A11Y node map
//  2. For each DOM node that has a data-sightmap-id attribute, look up the
//     ProbeComponent and merge in A11Y role/name/value/ignored/properties
//  3. Walk domRoot to reconstruct parent-child links, set NthChild
//  4. Return the root ComponentNode
//
// The string selector from ProbeComponent is parsed into a SelectorPart using
// sightmap.ParseSightmapSelector. On parse error, a SelectorPart with just Tag set
// (from TagName) is used as a fallback.
func BuildTree(
	probe *ProbeResult,
	a11y []A11YNode,
	domRoot *DOMNode,
) (*sightmap.ComponentNode, error) {
	// 1. Index probe results by ID.
	probeByID := make(map[string]*ProbeComponent, len(probe.Results))
	for i := range probe.Results {
		p := &probe.Results[i]
		probeByID[p.Id] = p
	}

	// 2. Build A11Y lookup map keyed by BackendDOMNodeID.
	a11yByID := make(map[int]*A11YNode, len(a11y))
	for i := range a11y {
		n := &a11y[i]
		a11yByID[n.BackendDOMNodeID] = n
	}

	// 3. Walk the DOM tree.
	root, children := walkDOMNode(domRoot, probeByID, a11yByID)
	if root != nil {
		return root, nil
	}

	// domRoot had no sightmap ID; return the first top-level component child.
	if len(children) > 0 {
		return children[0], nil
	}

	return nil, fmt.Errorf("extract: no component nodes found in DOM tree")
}

// walkDOMNode recursively walks the DOM subtree rooted at node.
//
// It returns (thisNode, compChildren):
//   - thisNode is the ComponentNode for this DOM node if it carries a
//     data-sightmap-id attribute; otherwise nil.
//   - compChildren is the ordered list of ComponentNodes found among this
//     node's descendants (used when thisNode is nil so callers can attach them
//     to the nearest ancestor that does have a sightmap ID).
func walkDOMNode(
	node *DOMNode,
	probeByID map[string]*ProbeComponent,
	a11yByID map[int]*A11YNode,
) (*sightmap.ComponentNode, []*sightmap.ComponentNode) {
	// Prune non-content nodes and their whole subtrees before recursing: the CLI's
	// own injected overlay, plus document-metadata / script / style tags that never
	// represent app content. Returning (nil, nil) drops the node WITHOUT promoting
	// its descendants, so tree-out stays rendered app content only (sightmap-f422).
	if isNonContentNode(node) {
		return nil, nil
	}

	// Treat shadow roots as ordinary children (appended after regular children
	// to preserve document order of the light tree first).
	allDOM := make([]*DOMNode, 0, len(node.Children)+len(node.ShadowRoots))
	allDOM = append(allDOM, node.Children...)
	allDOM = append(allDOM, node.ShadowRoots...)

	// Recursively collect component children.
	var compChildren []*sightmap.ComponentNode
	for _, child := range allDOM {
		childNode, grandchildren := walkDOMNode(child, probeByID, a11yByID)
		if childNode != nil {
			compChildren = append(compChildren, childNode)
		} else {
			// No component node here — promote descendants to this level.
			compChildren = append(compChildren, grandchildren...)
		}
	}

	// Assign 1-based NthChild positions among the collected component children
	// before we attach them to any parent.
	for i, c := range compChildren {
		c.NthChild = i + 1
	}

	// Check whether this DOM node is tagged with a sightmap ID.
	sightmapID := domAttr(node.Attributes, "data-sightmap-id")
	if sightmapID == "" {
		return nil, compChildren
	}

	pc := probeByID[sightmapID]
	if pc == nil {
		// Sightmap ID present but no matching probe component — skip gracefully.
		return nil, compChildren
	}

	// Parse the CSS selector string; fall back to TagName on error.
	el := elementFor(pc)

	// Merge A11Y data.
	a11yNode := a11yByID[node.BackendNodeID]
	role, name, value, ignored, props := mergeA11Y(pc, a11yNode)

	compNode := &sightmap.ComponentNode{
		Id:            pc.Id,
		Role:          role,
		Name:          name,
		Text:          normalizeText(pc.Text),
		RawText:       normalizeText(pc.RawText),
		Value:         value,
		Properties:    props,
		State:         nodeState(pc.State, props),
		Element:       el,
		Bounds:        pc.Bounds,
		IsVisible:     pc.IsVisible,
		IsInteractive: pc.IsInteractive,
		InViewport:    pc.InViewport,
		IsIgnored:     ignored,
		Children:      compChildren,
		// NthChild is set by the parent's walkDOMNode call.
	}

	return compNode, nil
}

// nodeState merges the probe's native-property state with the accessibility
// tree's, the AX value winning: it reflects ARIA overrides and custom widgets
// the probe's tag rules do not know. Empty values are dropped so dom.state
// never surfaces "" for a state the node does not report. `focused` is the
// probe's alone: it is defined as the element being its document's active
// element and carried only on a node that can take focus, a rule the AX tree's
// own focus flag does not follow.
func nodeState(probe, ax map[string]string) map[string]string {
	var out map[string]string
	set := func(name, v string) {
		if v == "" {
			return
		}
		if out == nil {
			out = make(map[string]string, len(sightmap.StateNames))
		}
		out[name] = v
	}
	for _, name := range sightmap.StateNames {
		set(name, probe[name])
		if name != sightmap.StateFocused {
			set(name, ax[name])
		}
	}
	return out
}

// normalizeText collapses every run of whitespace (spaces, tabs, newlines) to a
// single space and trims the ends, giving component text one clean shape
// regardless of how the source DOM laid it out. This is what innerText and the
// accessible-name algorithm already do for inline content, so a role-less
// node's captured text renders the same way its accessible name would. Applied
// once at the build boundary so every downstream consumer sees the same value.
func normalizeText(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// elementFor parses ProbeComponent.Selector with sightmap.ParseSightmapSelector and
// projects the last (most-specific) compound into an observed Element. On any
// error it falls back to an Element with Tag = strings.ToLower(pc.TagName).
//
// The returned Element has its Classes duplicated into Attrs["class"] to support
// attribute selectors like [class*="partial"], [class^="prefix-"], etc.
func elementFor(pc *ProbeComponent) *sightmap.Element {
	var el *sightmap.Element
	if pc.Selector != "" {
		parsed, err := sightmap.ParseSightmapSelector(pc.Selector)
		if err == nil && len(parsed.Parts) > 0 {
			p := parsed.Parts[len(parsed.Parts)-1]
			el = &sightmap.Element{Tag: p.Tag, Id: p.Id, Classes: p.Classes, Attrs: p.Attrs}
		}
	}
	if el == nil {
		el = &sightmap.Element{Tag: strings.ToLower(pc.TagName)}
	}

	// Overlay the full observed attribute set so offline matching sees every
	// attribute the live DOM carries, not just the subset the generated
	// selector encoded. Raw live values win over the selector-parsed subset
	// (they're what a live querySelector would compare against).
	for name, val := range pc.Attributes {
		if el.Attrs == nil {
			el.Attrs = make(map[string]string)
		}
		el.Attrs[name] = val
	}

	// Duplicate classes into Attrs["class"] for attribute selector support.
	// (pc.Attributes usually already carries "class"; this keeps the fallback
	// path — where el came only from a parsed selector — correct too.)
	if len(el.Classes) > 0 {
		if el.Attrs == nil {
			el.Attrs = make(map[string]string)
		}
		if _, ok := el.Attrs["class"]; !ok {
			el.Attrs["class"] = strings.Join(el.Classes, " ")
		}
	}

	return el
}

// mergeA11Y derives role/name/value/ignored/properties from the A11Y tree.
//
// Rules:
//   - A11Y node found → populate from a11y fields; "WebArea" role → "document".
//   - A11Y node absent, TagName == "#text" → Role = "StaticText".
//   - A11Y node absent, any other tag     → Role = "none", IsIgnored = true.
func mergeA11Y(
	pc *ProbeComponent,
	a11y *A11YNode,
) (role, name, value string, ignored bool, props map[string]string) {
	if a11y != nil {
		role = a11yString(a11y.Role)
		if role == "WebArea" {
			role = "document"
		}
		name = a11yString(a11y.Name)
		value = a11yString(a11y.Value)
		ignored = a11y.Ignored

		if len(a11y.Properties) > 0 {
			props = make(map[string]string, len(a11y.Properties))
			for _, p := range a11y.Properties {
				props[p.Name] = a11yString(p.Value)
			}
		}
		return
	}

	// No A11Y node.
	if pc.TagName == "#text" {
		role = "StaticText"
	} else {
		role = "none"
		ignored = true
	}
	return
}

// a11yString converts an *A11YValue to a plain string.
// The Value field is an interface{} decoded from JSON and may be a string,
// bool, float64, or nil. Returns "" for nil receiver or nil value.
func a11yString(v *A11YValue) string {
	if v == nil || v.Value == nil {
		return ""
	}
	return fmt.Sprintf("%v", v.Value)
}

// nonContentTags are DOM elements that never carry app content a sightmap should
// map — document metadata and script/style. They and their subtrees are pruned
// from the component tree so tree-out is rendered content only.
var nonContentTags = map[string]bool{
	"HEAD": true, "SCRIPT": true, "STYLE": true, "META": true,
	"LINK": true, "TITLE": true, "NOSCRIPT": true, "TEMPLATE": true, "BASE": true,
}

// isNonContentNode reports whether a DOM node should be pruned from the tree:
// either a non-content tag (above) or one of the CLI's own injected overlay
// elements (#__sightmap-overlay / #__sightmap-tooltip), which otherwise leak in
// as visible, non-ignored bogus candidates.
func isNonContentNode(node *DOMNode) bool {
	if nonContentTags[strings.ToUpper(node.NodeName)] {
		return true
	}
	switch domAttr(node.Attributes, "id") {
	case "__sightmap-overlay", "__sightmap-tooltip":
		return true
	}
	return false
}

// domAttr reads a named attribute from a flat CDP attributes slice whose
// layout is [name₀, val₀, name₁, val₁, …]. Returns "" if not found.
func domAttr(attrs []string, name string) string {
	for i := 0; i+1 < len(attrs); i += 2 {
		if attrs[i] == name {
			return attrs[i+1]
		}
	}
	return ""
}
