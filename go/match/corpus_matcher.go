package match

import (
	"slices"
	"sync"

	"github.com/sightmap/sightmap/go/sightmap"
)

// Matcher is the matching engine for a Corpus. It compiles the corpus's
// component definitions into NFA queries — lazily, cached per view — and
// runs them against a live component tree. The Corpus itself is pure data; build
// a Matcher when you need to match against it.
//
// A Matcher holds a per-view compiled-query cache and is safe for concurrent use.
// Create one per Corpus and reuse it so the cache is shared across calls.
type Matcher struct {
	corpus        *sightmap.Corpus
	consumerRules []PrivacyRule
	mu            sync.Mutex
	// cache is keyed by the view a URL selects (Corpus.ViewIndexForURL;
	// -1: none, globals only): what is compiled depends on nothing else,
	// and a site has many more URLs than views. views memoizes URL -> view, one
	// small int per distinct URL string for the matcher's lifetime.
	cache map[int]*queryCacheEntry
	views map[string]int
}

// NewMatcher returns a Matcher bound to corpus.
func NewMatcher(corpus *sightmap.Corpus, opts ...Option) *Matcher {
	m := &Matcher{corpus: corpus}
	for _, o := range opts {
		o(m)
	}
	return m
}

// queryCacheEntry stores the merged component list and compiled queries for one
// view. Compilation is the expensive step, so it is cached per view.
type queryCacheEntry struct {
	components []sightmap.ComponentDef
	queries    []MatchQuery
	index      *queryIndex
	capture    *captureSet
	// combined is queries followed by the capture rules, so Match resolves
	// names, privacy and watch in one traversal.
	combined      []MatchQuery
	combinedIndex *queryIndex
	// narrow orders this entry's queries by selector specificity, so a node
	// claimed by several definitions goes to the most specific (SEP-0023).
	narrow specificity
	// set is combined as a missingSet, with its key ids in setFor
	// (MatchConflictsCached).
	set    *missingSet
	setFor *ClaimCache
}

// entryFor returns the cached (or freshly compiled) queries for pageURL.
func (m *Matcher) entryFor(pageURL string) *queryCacheEntry {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.cache == nil {
		m.cache = make(map[int]*queryCacheEntry)
		m.views = make(map[string]int)
	}
	v, ok := m.views[pageURL]
	if !ok {
		v = m.corpus.ViewIndexForURL(pageURL)
		m.views[pageURL] = v
	}
	return m.entryForIndex(v)
}

// entryForView returns the cached (or freshly compiled) queries for a view
// chosen without a URL. View names need not be unique, so a view of this
// corpus is keyed by its position, like the one a URL selects; any other view
// is compiled and not cached.
func (m *Matcher) entryForView(view *sightmap.ViewDef) *queryCacheEntry {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.cache == nil {
		m.cache = make(map[int]*queryCacheEntry)
		m.views = make(map[string]int)
	}
	if view == nil {
		return m.entryForIndex(-1)
	}
	for i := range m.corpus.Views {
		if &m.corpus.Views[i] == view {
			return m.entryForIndex(i)
		}
	}
	return m.compile(view)
}

// entryForIndex returns the entry for the view at index v of the corpus (-1:
// none, globals only), compiling it on a miss. The caller holds m.mu.
func (m *Matcher) entryForIndex(v int) *queryCacheEntry {
	if e, ok := m.cache[v]; ok {
		return e
	}
	var view *sightmap.ViewDef
	if v >= 0 {
		view = &m.corpus.Views[v]
	}
	e := m.compile(view)
	m.cache[v] = e
	return e
}

// compile builds the queries for view's components (plus globals).
func (m *Matcher) compile(view *sightmap.ViewDef) *queryCacheEntry {
	compList := m.corpus.ComponentsForView(view)
	queries, _ := ParseQueries(compList)
	e := &queryCacheEntry{
		components: compList,
		queries:    queries,
		index:      newQueryIndex(queries),
		capture:    compileCapture(captureDefsForView(m.corpus, view), m.consumerRules),
	}
	e.combined = append(append([]MatchQuery(nil), queries...), e.capture.queries...)
	e.combinedIndex = newQueryIndex(e.combined)
	return e
}

// Match applies the corpus to a pre-built component tree for pageURL: it
// selects the matching view (falling back to global components), compiles the
// queries if not already cached, then runs the NFA matcher over root. Returns
// nil when root is nil or no queries apply.
func (m *Matcher) Match(root *sightmap.ComponentNode, pageURL string) map[*sightmap.ComponentNode]*sightmap.ComponentMatch {
	result, _ := m.match(root, pageURL, false, m.entryFor)
	return result
}

// MatchView is Match for a tree that has no URL to select a view by, such as a
// native app screen: it applies view's components (plus non-colliding globals),
// or the globals alone when view is nil. The caller chooses the view.
func (m *Matcher) MatchView(root *sightmap.ComponentNode, view *sightmap.ViewDef) map[*sightmap.ComponentNode]*sightmap.ComponentMatch {
	result, _ := m.match(root, "", false, func(string) *queryCacheEntry { return m.entryForView(view) })
	return result
}

// MatchConflicts is Match and Conflicts in one traversal of root: the same
// two answers, for half the walking.
func (m *Matcher) MatchConflicts(root *sightmap.ComponentNode, pageURL string) (map[*sightmap.ComponentNode]*sightmap.ComponentMatch, []sightmap.Conflict) {
	return m.match(root, pageURL, true, m.entryFor)
}

// match is Match, and with conflicts also what Conflicts reports: a capture
// rule never names a node, so the naming claims a node collects here are the
// claims Conflicts walks for, in the same order.
//
// entryOf names the compiled queries of each document by its URL.
func (m *Matcher) match(root *sightmap.ComponentNode, pageURL string, conflicts bool, entryOf func(string) *queryCacheEntry) (map[*sightmap.ComponentNode]*sightmap.ComponentMatch, []sightmap.Conflict) {
	if root == nil {
		return nil, nil
	}
	var result map[*sightmap.ComponentNode]*sightmap.ComponentMatch
	var out []sightmap.Conflict
	eachDoc(root, pageURL, func(d frameDoc) []frameDoc {
		r, c, frames := m.matchDoc(d, conflicts, entryOf(d.url))
		out = append(out, c...)
		switch {
		case r == nil:
		case result == nil:
			result = r
		default:
			for n, cm := range r {
				result[n] = cm
			}
		}
		return frames
	})
	return result, out
}

// matchDoc is match for one document, without descending into the frame
// documents it hosts: it returns them for the caller to match in their turn.
func (m *Matcher) matchDoc(d frameDoc, conflicts bool, entry *queryCacheEntry) (map[*sightmap.ComponentNode]*sightmap.ComponentMatch, []sightmap.Conflict, []frameDoc) {
	root := d.root
	if len(entry.queries) == 0 {
		// No naming query, but the document's floor still covers its frames.
		return nil, nil, framesIn(root, max(d.inherit, entry.capture.floor))
	}

	var out []sightmap.Conflict
	var frames []frameDoc
	result := make(map[*sightmap.ComponentNode]*sightmap.ComponentMatch)
	defByNode := make(map[*sightmap.ComponentNode]*sightmap.ComponentDef)

	// Names, privacy and watch resolve in one traversal. A node's matches all
	// arrive before onNode fires for it, so per-node state needs no maps, and
	// privacy folds down a depth-indexed stack (SEP-0009). A capture rule never
	// names a node, whatever its order.
	var (
		claims   []*MatchQuery            // the node's naming matches, in match order
		named    *sightmap.ComponentMatch // the node's name, resolved in onNode
		local    int                      // strictest privacy declared on the node
		watched  []string                 // watched components matching the node
		watchDef []*sightmap.ComponentDef // their definitions, for identity dedup
		eff      []int                    // effective privacy by depth
		// declared is the strictest privacy declared on each node that has one.
		// A form control's name is vetted against unnamed nodes too, whose
		// effective privacy the resolver folds from these on demand.
		declared map[*sightmap.ComponentNode]int
	)
	onMatch := func(node *sightmap.ComponentNode, q *MatchQuery) {
		if q.privacyRank != rankNone || q.watch {
			local = max(local, q.privacyRank)
			// Dedupe by definition, not name: a component with several
			// selectors is recorded once, and two distinct components sharing a
			// name are both recorded.
			if q.watch && !slices.Contains(watchDef, q.Def) {
				watchDef = append(watchDef, q.Def)
				watched = append(watched, q.Name)
			}
			return
		}
		claims = append(claims, q)
	}
	onNode := func(node *sightmap.ComponentNode, depth int) {
		parent := d.inherit
		if depth > 0 {
			parent = eff[depth-1]
		}
		e := max(foldRank(parent, local), entry.capture.floor)
		eff = append(eff[:depth], e)
		frames = append(frames, framesOf(node, e)...)
		if local != rankNone {
			if declared == nil {
				declared = map[*sightmap.ComponentNode]int{}
			}
			declared[node] = local
		}
		// The most specific claim names the node; among claims the selector text
		// cannot order, the first in match order does, as before.
		if claims = entry.narrow.mostSpecific(claims); conflicts && len(claims) >= 2 {
			if c, ok := conflictAt(node, claims); ok {
				out = append(out, c)
			}
		}
		if len(claims) > 0 {
			q := claims[0]
			named = &sightmap.ComponentMatch{Name: q.Name}
			if q.Def != nil {
				named.ID, named.RefID = q.Def.ID, q.Def.RefID
				named.Memory = q.Def.Memory
				named.Tags = q.Def.Tags
				defByNode[node] = q.Def
			}
			result[node] = named
			named.Privacy = rankNames[e]
			if len(watched) > 0 {
				slices.Sort(watched)
				named.Watched, named.Watch = watched, true
			}
		}
		claims, named, local, watched, watchDef = claims[:0], nil, rankNone, nil, nil
	}
	walkMatches(root, entry.combined, entry.combinedIndex, onMatch, onNode)

	// Declared component properties resolve over the matched tree (SEP-0010):
	// dom.* sources read the node itself; component and component.exists resolve
	// a descendant matched component. No live DOM is required.
	resolveComponentProperties(&propResolver{root: root, result: result, defByNode: defByNode, declared: declared, rootRank: d.inherit, floor: entry.capture.floor})
	return result, out, frames
}

// Components returns the merged component list for pageURL (view components plus
// non-colliding globals) — the compiled inventory, for tools that need the
// definitions without a tree to match against. Cached alongside the queries.
func (m *Matcher) Components(pageURL string) []sightmap.ComponentDef {
	return m.entryFor(pageURL).components
}

// Conflicts returns the nodes in root directly matched by more than one distinct
// component DEFINITION for pageURL. One definition matching many nodes (e.g. a
// list of cards) is normal and never reported; one node claimed by several
// definitions is the ambiguity, since Match keeps only one. A claim that
// another claim is strictly more specific than is not an ambiguity (SEP-0023):
// the more specific definition names it, as Match resolves it. It reuses the same
// cached queries as Match, so it sees exactly the same matches.
//
// Claims are deduplicated by DEFINITION, not by name. A component name is unique
// only within its parent, so deduplicating by name silently discarded every
// conflict between two same-named definitions — which is not a corner case: a
// production sign-in corpus had five nodes each claimed by two definitions that
// happened to share a name, and this reported none of them. MatchQuery carries
// Def for exactly this reason. A definition with several alternative selectors
// still counts once, since they are one definition, and so do a global and its
// $ref expansions, which are copies of one definition.
func (m *Matcher) Conflicts(root *sightmap.ComponentNode, pageURL string) []sightmap.Conflict {
	return conflictsWith(root, pageURL, m.entryFor)
}

// ConflictsView is Conflicts for a view chosen without a URL; see MatchView.
func (m *Matcher) ConflictsView(root *sightmap.ComponentNode, view *sightmap.ViewDef) []sightmap.Conflict {
	return conflictsWith(root, "", func(string) *queryCacheEntry { return m.entryForView(view) })
}

func conflictsWith(root *sightmap.ComponentNode, pageURL string, entryOf func(string) *queryCacheEntry) []sightmap.Conflict {
	if root == nil {
		return nil
	}
	var out []sightmap.Conflict
	eachDoc(root, pageURL, func(d frameDoc) []frameDoc {
		entry := entryOf(d.url)
		if len(entry.queries) == 0 {
			return framesIn(d.root, rankNone)
		}
		// A node's matches all arrive before onNode fires for it, so each node's
		// claims are resolved there, in depth-first order, without a map.
		var frames []frameDoc
		var claims []*MatchQuery
		onMatch := func(_ *sightmap.ComponentNode, q *MatchQuery) { claims = append(claims, q) }
		onNode := func(node *sightmap.ComponentNode, _ int) {
			frames = append(frames, framesOf(node, rankNone)...)
			if len(claims) >= 2 {
				if c, ok := conflictAt(node, entry.narrow.mostSpecific(claims)); ok {
					out = append(out, c)
				}
			}
			claims = claims[:0]
		}
		walkMatches(d.root, entry.queries, entry.index, onMatch, onNode)
		return frames
	})
	return out
}

// conflictAt reports the conflict on node among claims, its most specific
// claims: one entry per distinct definition, a conflict when there are two or
// more.
func conflictAt(node *sightmap.ComponentNode, claims []*MatchQuery) (sightmap.Conflict, bool) {
	var c sightmap.Conflict
	for _, q := range claims {
		dup := false
		for i, d := range c.Defs {
			if sameClaimant(d, q.Def, c.Names[i], q.Name) {
				dup = true
				break
			}
		}
		if !dup {
			c.Defs = append(c.Defs, q.Def)
			c.Names = append(c.Names, q.Name)
		}
	}
	if len(c.Defs) < 2 {
		return sightmap.Conflict{}, false
	}
	c.Node = node
	return c, true
}

// sameClaimant reports whether two claims on a node come from one definition.
// Defs instantiated from the same global (the global itself and each $ref
// expansion of it) share an Origin; any other def is identified by its pointer.
// Queries built without a Def (never the case via ParseQueries) fall back to
// comparing names.
func sameClaimant(a, b *sightmap.ComponentDef, aName, bName string) bool {
	switch {
	case a == nil || b == nil:
		return a == nil && b == nil && aName == bName
	case a == b:
		return true
	default:
		return a.Origin != "" && a.Origin == b.Origin
	}
}
