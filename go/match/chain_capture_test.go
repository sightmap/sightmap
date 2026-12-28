package match_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/sightmap/sightmap/go/match"
	"github.com/sightmap/sightmap/go/sightmap"
)

// checkChainCapture resolves every root-to-node chain under root and checks it,
// at every depth, against the tree-walk spine resolution and against full-tree
// Privacy and Watched on the same nodes. It returns the chains checked.
func checkChainCapture(t *testing.T, label string, m *match.Matcher, root *sightmap.ComponentNode, pageURL string) int {
	t.Helper()
	privacy, watched := m.Privacy(root, pageURL), m.Watched(root, pageURL)
	checked := 0
	var walk func(n *sightmap.ComponentNode, path []*sightmap.ComponentNode, chain []sightmap.Element)
	walk = func(n *sightmap.ComponentNode, path []*sightmap.ComponentNode, chain []sightmap.Element) {
		path = append(slices.Clip(path), n)
		chain = append(slices.Clip(chain), *n.Element)
		gotP, gotW := m.PrivacyForChain(chain, pageURL), m.WatchedForChain(chain, pageURL)
		spineP, spineW := m.ChainCaptureSpine(chain, pageURL)
		if len(gotP) != len(chain) || len(gotW) != len(chain) {
			t.Fatalf("%s: chain of %d gave %d privacy and %d watched entries", label, len(chain), len(gotP), len(gotW))
		}
		for d, node := range path {
			if gotP[d] != spineP[d] || !slices.Equal(gotW[d], spineW[d]) {
				t.Fatalf("%s: depth %d of %d: chain %q %v, spine %q %v", label, d, len(chain), gotP[d], gotW[d], spineP[d], spineW[d])
			}
			if gotP[d] != privacy[node] {
				t.Fatalf("%s: depth %d of %d: chain privacy %q, tree %q", label, d, len(chain), gotP[d], privacy[node])
			}
			if !slices.Equal(gotW[d], watched[node]) {
				t.Fatalf("%s: depth %d of %d: chain watched %v, tree %v", label, d, len(chain), gotW[d], watched[node])
			}
		}
		checked++
		for _, c := range n.Children {
			walk(c, path, chain)
		}
	}
	if root != nil {
		walk(root, nil, nil)
	}
	return checked
}

// TestChainCapture_EqualsTree: subject-indexed chain resolution equals the
// tree-walk spine and full-tree resolution, on every hand-written resolution
// case and on seeded generated corpora, trees and consumer rules.
func TestChainCapture_EqualsTree(t *testing.T) {
	cases := 0
	for _, set := range [][]resolutionCase{privacyCases, profileCases} {
		for _, c := range set {
			m := match.NewMatcher(loadCorpus(t, c.yaml))
			cases += checkChainCapture(t, c.name, m, c.tree, c.url)
		}
	}
	consumer := []match.PrivacyRule{
		{Selector: ".c001", Privacy: "block"},
		{Selector: `[data-component="Comp3"] .c010`, Privacy: "mask"},
		{Selector: "li > a", Privacy: "mask"},
	}
	generated, privacy, watched := 0, map[string]int{}, 0
	for seed := uint64(1); seed <= 40; seed++ {
		for _, exotic := range []bool{false, true} {
			corpus := randomCaptureCorpus(seed, 10+int(seed)*3, exotic)
			root := benchTree(seed, 300, 10+int(seed)*3, exotic)
			opts := []match.Option(nil)
			if seed%4 == 0 {
				opts = append(opts, match.WithPrivacyRules(consumer...))
			}
			m := match.NewMatcher(corpus, opts...)
			generated += checkChainCapture(t, fmt.Sprintf("seed %d exotic %v", seed, exotic), m, root, "")
			for _, p := range m.Privacy(root, "") {
				privacy[p]++
			}
			watched += len(m.Watched(root, ""))
		}
	}
	// The benchmark corpus and chains: deep chains with many rules.
	for _, rules := range []int{100, 1000} {
		m := match.NewMatcher(benchCaptureCorpus(1, rules))
		for seed := uint64(1); seed <= 20; seed++ {
			chain := benchPrivacyChain(seed, 8+int(seed)*6)
			var root *sightmap.ComponentNode
			for i := len(chain) - 1; i >= 0; i-- {
				node := &sightmap.ComponentNode{Element: &chain[i]}
				if root != nil {
					node.Children = []*sightmap.ComponentNode{root}
				}
				root = node
			}
			generated += checkChainCapture(t, fmt.Sprintf("bench rules %d seed %d", rules, seed), m, root, "")
		}
	}
	for _, p := range []string{"unmask", "mask", "block"} {
		if privacy[p] == 0 {
			t.Errorf("no generated node resolved to %q", p)
		}
	}
	if watched == 0 {
		t.Error("no generated node was watched")
	}
	t.Logf("%d hand-written and %d generated chains agree at every depth (%d watched nodes); privacy %v", cases, generated, watched, privacy)
}

// TestChainCapture_SubjectKeys: rules keyed on each kind of subject
// requirement (id, attribute value folded for case, attribute presence, class,
// tag) all reach the element, and the strictest wins.
func TestChainCapture_SubjectKeys(t *testing.T) {
	m := match.NewMatcher(loadCorpus(t, `components:
  - name: ById
    selector: 'form #card'
    privacy: mask
  - name: ByAttr
    selector: 'input[type=PASSWORD]'
    privacy: block
  - name: ByPresence
    selector: 'section > [data-secret]'
    privacy: mask
  - name: ByClass
    selector: '.note'
    privacy: unmask
  - name: ByTag
    selector: 'section textarea'
    privacy: mask
  - name: Watched
    selector: 'section [data-secret]:not(.quiet)'
    watch: true
`))
	in := func(tag string, mut func(*sightmap.Element)) sightmap.Element {
		e := sightmap.Element{Tag: tag}
		mut(&e)
		return e
	}
	chain := []sightmap.Element{
		{Tag: "body"},
		{Tag: "form"},
		{Tag: "section"},
		in("input", func(e *sightmap.Element) {
			e.Id = "card"
			e.Attrs = map[string]string{"type": "password", "data-secret": ""}
		}),
	}
	if got, want := m.PrivacyForChain(chain, ""), []string{"", "", "", "block"}; !slices.Equal(got, want) {
		t.Errorf("PrivacyForChain = %q, want %q", got, want)
	}
	if got := m.WatchedForChain(chain, ""); !slices.Equal(got[3], []string{"Watched"}) || got[2] != nil {
		t.Errorf("WatchedForChain = %v, want Watched at the leaf only", got)
	}
	chain[3] = in("textarea", func(e *sightmap.Element) { e.Classes = []string{"note", "quiet"} })
	if got, want := m.PrivacyForChain(chain, ""), []string{"", "", "", "mask"}; !slices.Equal(got, want) {
		t.Errorf("PrivacyForChain = %q, want %q", got, want)
	}
	if got := m.WatchedForChain(chain, ""); got[3] != nil {
		t.Errorf("WatchedForChain = %v, want nothing watched", got)
	}
}

// TestChainCapture_ZeroAllocs: past the returned slice, resolving privacy for
// a chain allocates nothing, and resolving watch allocates only for elements a
// watched component matches.
func TestChainCapture_ZeroAllocs(t *testing.T) {
	for _, rules := range []int{100, 1000} {
		m := match.NewMatcher(benchCaptureCorpus(1, rules))
		for _, depth := range []int{8, 32, 128} {
			chain := benchPrivacyChain(1, depth)
			m.PrivacyForChain(chain, "")
			if a := testing.AllocsPerRun(50, func() { m.PrivacyForChain(chain, "") }); a > 1 {
				t.Errorf("rules %d depth %d: PrivacyForChain allocates %.0f times, want 1 (the result)", rules, depth, a)
			}
			hits := 0
			for _, names := range m.WatchedForChain(chain, "") {
				if names != nil {
					hits++
				}
			}
			if a := testing.AllocsPerRun(50, func() { m.WatchedForChain(chain, "") }); a > float64(1+hits) {
				t.Errorf("rules %d depth %d: WatchedForChain allocates %.0f times, want at most %d", rules, depth, a, 1+hits)
			}
		}
	}
}

// TestChainCapture_FrameInheritsHostPrivacy: a chain inside a child frame's
// document resolves as full-tree Privacy does, which starts the document at
// the effective privacy of the iframe hosting it. The frame's view has no rule
// of its own for the chain, so only the inherited privacy can supply one.
func TestChainCapture_FrameInheritsHostPrivacy(t *testing.T) {
	m := match.NewMatcher(loadCorpus(t, `views:
  - name: Host
    route: /
    components:
      - name: Ad
        selector: 'iframe.ad'
        privacy: block
      - name: Note
        selector: 'iframe.note'
        privacy: mask
  - name: Widget
    route: /sandbox
    components:
      - name: Unrelated
        selector: '.nothing'
        privacy: block
`))
	el := func(tag string, classes ...string) *sightmap.Element {
		return &sightmap.Element{Tag: tag, Classes: classes}
	}
	for _, c := range []struct {
		iframeClass string
		want        string
	}{{"ad", "block"}, {"note", "mask"}, {"plain", ""}} {
		p := &sightmap.ComponentNode{Id: "1_2", Element: el("p")}
		doc := &sightmap.ComponentNode{Id: "1_1", FrameURL: "http://localhost/sandbox", Element: el("html"),
			Children: []*sightmap.ComponentNode{{Id: "1_3", Element: el("body"), Children: []*sightmap.ComponentNode{p}}}}
		iframe := &sightmap.ComponentNode{Id: "2", Element: el("iframe", c.iframeClass), Children: []*sightmap.ComponentNode{doc}}
		root := &sightmap.ComponentNode{Id: "3", Element: el("div"), Children: []*sightmap.ComponentNode{iframe}}
		doc.Children[0].Children = []*sightmap.ComponentNode{p}

		tree := m.Privacy(root, "http://localhost/")
		if got := tree[p]; got != c.want {
			t.Fatalf("iframe.%s: full tree gives %q for the frame's element, want %q", c.iframeClass, got, c.want)
		}
		host := m.PrivacyForChain([]sightmap.Element{*root.Element, *iframe.Element}, "http://localhost/")
		chain := []sightmap.Element{*doc.Element, *doc.Children[0].Element, *p.Element}
		got := m.PrivacyForFrameChain(chain, "http://localhost/sandbox", host[len(host)-1])
		if leaf := got[len(got)-1]; leaf != c.want {
			t.Errorf("iframe.%s: PrivacyForFrameChain leaf = %q, want %q as in the full tree", c.iframeClass, leaf, c.want)
		}
		if leaf := m.PrivacyForChain(chain, "http://localhost/sandbox"); c.want != "" && leaf[len(leaf)-1] == c.want {
			t.Errorf("iframe.%s: PrivacyForChain should not see the host, got %q", c.iframeClass, leaf)
		}
	}
}

// TestChainCapture_WatchedKeepsDistinctDefinitionsWithOneName: two components
// that share a name under different parents are two definitions, and the chain
// reports both, as the full tree does.
func TestChainCapture_WatchedKeepsDistinctDefinitionsWithOneName(t *testing.T) {
	m := match.NewMatcher(loadCorpus(t, `components:
  - name: Field
    selector: 'input.a'
    watch: true
  - name: Field
    selector: 'input.b'
    watch: true
`))
	el := &sightmap.Element{Tag: "input", Classes: []string{"a", "b"}}
	node := &sightmap.ComponentNode{Id: "1", Element: el}
	want := m.Watched(node, "")[node]
	if len(want) != 2 {
		t.Fatalf("full tree names %v, want the name twice", want)
	}
	got := m.WatchedForChain([]sightmap.Element{*el}, "")
	if !slices.Equal(got[0], want) {
		t.Errorf("WatchedForChain = %v, want %v as in the full tree", got[0], want)
	}
	checkChainCapture(t, "shared name", m, node, "")
}

// TestChainCapture_SharedSubjectAllocatesOnce: 65 privacy rules ending in one
// class overflow any fixed candidate buffer for every element carrying it, yet
// a chain still allocates only its result once the pooled storage has grown.
func TestChainCapture_SharedSubjectAllocatesOnce(t *testing.T) {
	var defs []sightmap.ComponentDef
	for i := range 65 {
		defs = append(defs, sightmap.ComponentDef{
			Name:      fmt.Sprintf("R%d", i),
			Selectors: []string{fmt.Sprintf("section.s%d .hot", i)},
			Privacy:   "mask",
		})
	}
	m := match.NewMatcher(&sightmap.Corpus{GlobalComponents: defs})
	chain := make([]sightmap.Element, 12)
	for i := range chain {
		chain[i] = sightmap.Element{Tag: "div", Classes: []string{"hot"}}
	}
	m.PrivacyForChain(chain, "")
	if a := testing.AllocsPerRun(50, func() { m.PrivacyForChain(chain, "") }); a > 1 {
		t.Errorf("PrivacyForChain allocates %.0f times on a shared subject, want 1 (the result)", a)
	}
}
