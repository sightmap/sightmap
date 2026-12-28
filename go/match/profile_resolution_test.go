package match_test

import (
	"reflect"
	"testing"

	"github.com/sightmap/sightmap/go/match"
	"github.com/sightmap/sightmap/go/sightmap"
)

// profileCases are SEP-0021's rules for privacy rules it rejects: a rule
// outside the capture-baseline profile, or whose subject matches nearly every
// element, never matches loosely. A block or mask covers the whole document;
// an unmask is ignored.
var profileCases = []resolutionCase{
	{
		name: "a block outside the profile covers the document",
		yaml: `components:
  - name: Secret
    selector: ':is(.a):is(.b)'
    privacy: block
  - name: Other
    selector: 'p.other'
`,
		tree: n("body", n("p.other")), target: "other", want: "block",
	},
	{
		name: "a block with two ids covers the document",
		yaml: `components:
  - name: Secret
    selector: '#a#b'
    privacy: block
  - name: Other
    selector: 'p.other'
`,
		tree: n("body", n("p.other")), target: "other", want: "block",
	},
	{
		name: "a block on an empty ~= value covers the document",
		yaml: `components:
  - name: Secret
    selector: '[a~=""]'
    privacy: block
  - name: Other
    selector: 'p.other'
`,
		tree: n("body", n("p.other")), target: "other", want: "block",
	},
	{
		name: "a block that depends on descendants covers the document",
		yaml: `components:
  - name: Payment
    selector: 'section:has(input[name=cardnumber])'
    privacy: block
  - name: Other
    selector: 'p.other'
`,
		tree: n("body", n("section", n("input[name=cardnumber]")), n("p.other")), target: "other", want: "block",
	},
	{
		name: "a child inheriting a parent's :has() covers the document",
		yaml: `components:
  - name: Card
    selector: '.card:has(.x)'
    children:
      - name: Cvc
        selector: 'input.cvc'
        privacy: block
  - name: Other
    selector: 'p.other'
`,
		tree: n("body", n("div.card", n("input.cvc")), n("p.other")), target: "other", want: "block",
	},
	{
		name: "one alternative outside the profile makes the mask cover the document",
		yaml: `components:
  - name: Hint
    selector: ['.ok', '.b:hover']
    privacy: mask
  - name: Other
    selector: 'p.other'
`,
		tree: n("body", n("p.other")), target: "other", want: "mask",
	},
	{
		name: "an unmask on '*' does not reopen a mask",
		yaml: `components:
  - name: Checkout
    selector: 'form.checkout'
    privacy: mask
  - name: Anything
    selector: '*'
    privacy: unmask
  - name: Field
    selector: 'input.f'
`,
		tree: n("body", n("form.checkout", n("input.f"))), target: "f", want: "mask",
	},
	{
		name: "an unmask on ':not(.x)' does not reopen a mask",
		yaml: `components:
  - name: Checkout
    selector: 'form.checkout'
    privacy: mask
  - name: NotX
    selector: ':not(.x)'
    privacy: unmask
  - name: Field
    selector: 'input.f'
`,
		tree: n("body", n("form.checkout", n("input.f"))), target: "f", want: "mask",
	},
	{
		name: "an unmask outside the profile is ignored",
		yaml: `components:
  - name: Checkout
    selector: 'form.checkout'
    privacy: mask
  - name: Hinted
    selector: 'input:is(.f)'
    privacy: unmask
`,
		tree: n("body", n("form.checkout", n("input.f"))), target: "f", want: "mask",
	},
}

func TestMatch_ProfileResolution(t *testing.T) {
	for _, c := range profileCases {
		t.Run(c.name, func(t *testing.T) {
			m := match.NewMatcher(loadCorpus(t, c.yaml))
			node := find(c.tree, c.target)
			cm := m.Match(c.tree, c.url)[node]
			if cm == nil {
				t.Fatalf("node .%s is not named by any component", c.target)
			}
			if cm.Privacy != c.want {
				t.Errorf("Match privacy = %q, want %q", cm.Privacy, c.want)
			}
			if got := m.Privacy(c.tree, c.url)[node]; got != c.want {
				t.Errorf("Privacy = %q, want %q", got, c.want)
			}
			if got := m.PrivacyForChain(elementsTo(c.tree, node), c.url); got[len(got)-1] != c.want {
				t.Errorf("PrivacyForChain = %q, want %q at the leaf", got, c.want)
			}
		})
	}
}

// pathTo returns the nodes from root to target, inclusive.
func pathTo(root, target *sightmap.ComponentNode) []*sightmap.ComponentNode {
	if root == target {
		return []*sightmap.ComponentNode{root}
	}
	for _, c := range root.Children {
		if p := pathTo(c, target); p != nil {
			return append([]*sightmap.ComponentNode{root}, p...)
		}
	}
	return nil
}

func elementsTo(root, target *sightmap.ComponentNode) []sightmap.Element {
	var out []sightmap.Element
	for _, n := range pathTo(root, target) {
		out = append(out, *n.Element)
	}
	return out
}

func TestPrivacy_ConsumerRules(t *testing.T) {
	corpus := loadCorpus(t, `components:
  - name: Ok
    selector: '.ok'
    privacy: unmask
  - name: Other
    selector: 'p.other'
`)
	tree := n("body", n("div.no-capture", n("p.ok")), n("p.other"))
	ok, other := find(tree, "ok"), find(tree, "other")
	for _, c := range []struct {
		name      string
		rule      match.PrivacyRule
		ok, other string
	}{
		{"a consumer block applies, and a corpus unmask cannot reopen it", match.PrivacyRule{Selector: ".no-capture", Privacy: "block"}, "block", ""},
		{"a consumer unmask is ignored", match.PrivacyRule{Selector: "p.other", Privacy: "unmask"}, "unmask", ""},
		{"a consumer mask outside the profile covers the document", match.PrivacyRule{Selector: "p:hover", Privacy: "mask"}, "mask", "mask"},
	} {
		got := match.NewMatcher(corpus, match.WithPrivacyRules(c.rule)).Privacy(tree, "")
		if got[ok] != c.ok || got[other] != c.other {
			t.Errorf("%s: ok=%q other=%q, want %q and %q", c.name, got[ok], got[other], c.ok, c.other)
		}
	}
}

func TestPrivacyAttributes(t *testing.T) {
	m := match.NewMatcher(loadCorpus(t, `components:
  - name: Card
    selector: 'form[data-form] input[name="cc"]:not([type=hidden])'
    privacy: block
  - name: Banner
    selector: '[data-banner]'
    watch: true
  - name: Named
    selector: '[data-ignored]'
`))
	if got, want := m.PrivacyAttributes(""), []string{"data-banner", "data-form", "name", "type"}; !reflect.DeepEqual(got, want) {
		t.Errorf("PrivacyAttributes = %v, want %v", got, want)
	}
}

// TestMatch_WatchOutsideProfileNotReported: SEP-0021 reports no watch rule the
// profile rejects.
func TestMatch_WatchOutsideProfileNotReported(t *testing.T) {
	m := match.NewMatcher(loadCorpus(t, `components:
  - name: Banner
    selector: '.banner'
  - name: FirstBanner
    selector: 'div:is(.banner)'
    watch: true
`))
	tree := n("body", n("div.banner"))
	if cm := m.Match(tree, "")[find(tree, "banner")]; cm == nil || cm.Watch {
		t.Errorf("a watch rule outside the profile must not be reported, got %v", cm)
	}
}

// TestPrivacy_FloorAppliesInAFrameWithNoQueries: a frame whose view has only a
// block rule the profile rejects has a floor and no queries, and the floor
// still covers the frame's elements. The host page declares no privacy.
func TestPrivacy_FloorAppliesInAFrameWithNoQueries(t *testing.T) {
	m := match.NewMatcher(loadCorpus(t, `views:
  - name: Host
    route: /
    components:
      - name: Frame
        selector: iframe
  - name: Widget
    route: /sandbox
    components:
      - name: Secret
        selector: 'div:has(.secret)'
        privacy: block
`))
	el := func(tag string) *sightmap.Element { return &sightmap.Element{Tag: tag} }
	inner := &sightmap.ComponentNode{Id: "1_2", Element: el("p")}
	doc := &sightmap.ComponentNode{Id: "1_1", FrameURL: "http://localhost/sandbox", Element: el("html"),
		Children: []*sightmap.ComponentNode{inner}}
	iframe := &sightmap.ComponentNode{Id: "2", Element: el("iframe"), Children: []*sightmap.ComponentNode{doc}}
	root := &sightmap.ComponentNode{Id: "3", Element: el("div"), Children: []*sightmap.ComponentNode{iframe}}

	got := m.Privacy(root, "http://localhost/")
	if got[inner] != "block" {
		t.Errorf("Privacy of a frame element = %q, want block (the frame's floor)", got[inner])
	}
	if got[root] != "" {
		t.Errorf("Privacy of the host root = %q, want none: the host declares no privacy", got[root])
	}
}

// TestMatch_FloorCoversAMaskedControlsUnnamedLabel: under a document-wide
// floor an unnamed label is masked too, so the control's name does not resolve
// through it into dom.text. Cached matching agrees.
func TestMatch_FloorCoversAMaskedControlsUnnamedLabel(t *testing.T) {
	corpus := loadCorpus(t, `components:
  - name: Secret
    selector: ':is(.a):is(.b)'
    privacy: mask
  - name: Field
    selector: '[data-f]'
    properties:
      - name: label
        extract: { from: dom.text }
`)
	field := cn("input", "data-f", "", "type", "text", "id", "x")
	field.Role, field.Name = "textbox", "Ann's card"
	lbl := nk(cn("label", "for", "x"), "LabelText", "", textNode("Ann's card"))
	root := cn("body")
	root.Children = []*sightmap.ComponentNode{lbl, field}

	m := match.NewMatcher(corpus)
	cached, _ := match.NewMatcher(corpus).MatchConflictsCached(match.NewClaimCache(), root, "")
	for name, res := range map[string]map[*sightmap.ComponentNode]*sightmap.ComponentMatch{
		"Match": m.Match(root, ""), "MatchConflictsCached": cached,
	} {
		cm := res[field]
		if cm == nil || cm.Privacy != "mask" {
			t.Fatalf("%s: field match = %+v, want a masked Field", name, cm)
		}
		if v, ok := cm.Property("label"); ok {
			t.Errorf("%s: label = %q, want it withheld: the floor masks the label", name, v.Value)
		}
	}
}

// TestMatch_FloorReachesFramesOfAHostWithNoNamingQuery: a host view whose only
// rule is a block the profile rejects has a floor and no naming query, and its
// frames still inherit the floor, in Match and in cached matching.
func TestMatch_FloorReachesFramesOfAHostWithNoNamingQuery(t *testing.T) {
	corpus := loadCorpus(t, `views:
  - name: Host
    route: /
    components:
      - name: Secret
        selector: 'div:has(.secret)'
        privacy: block
  - name: Widget
    route: /sandbox
    components:
      - name: Para
        selector: p
`)
	el := func(tag string) *sightmap.Element { return &sightmap.Element{Tag: tag} }
	inner := &sightmap.ComponentNode{Id: "1_2", Element: el("p")}
	doc := &sightmap.ComponentNode{Id: "1_1", FrameURL: "http://localhost/sandbox", Element: el("html"),
		Children: []*sightmap.ComponentNode{inner}}
	iframe := &sightmap.ComponentNode{Id: "2", Element: el("iframe"), Children: []*sightmap.ComponentNode{doc}}
	root := &sightmap.ComponentNode{Id: "3", Element: el("div"), Children: []*sightmap.ComponentNode{iframe}}

	cached, _ := match.NewMatcher(corpus).MatchConflictsCached(match.NewClaimCache(), root, "http://localhost/")
	for name, res := range map[string]map[*sightmap.ComponentNode]*sightmap.ComponentMatch{
		"Match": match.NewMatcher(corpus).Match(root, "http://localhost/"), "MatchConflictsCached": cached,
	} {
		if cm := res[inner]; cm == nil || cm.Privacy != "block" {
			t.Errorf("%s: frame element = %+v, want privacy block (the host's floor)", name, cm)
		}
	}
	sameResult(t, "host floor", root, corpus, match.NewClaimCache(), "http://localhost/")
}

// TestMatchConflictsCached_AppliesTheFloor: a named element in a document with
// a block the profile rejects is blocked, whether or not the claim cache serves it.
func TestMatchConflictsCached_AppliesTheFloor(t *testing.T) {
	corpus := loadCorpus(t, `components:
  - name: Secret
    selector: ':is(.a):is(.b)'
    privacy: block
  - name: Other
    selector: 'p.other'
`)
	tree := n("body", n("p.other"))
	got, _ := match.NewMatcher(corpus).MatchConflictsCached(match.NewClaimCache(), tree, "")
	if cm := got[find(tree, "other")]; cm == nil || cm.Privacy != "block" {
		t.Fatalf("cached privacy = %+v, want block", cm)
	}
	sameResult(t, "floor", tree, corpus, match.NewClaimCache(), "")
}
