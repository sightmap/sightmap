package sightmap

import (
	"net/url"
	"regexp"
	"sort"
	"strings"
)

// Corpus is the parsed, $ref-expanded, hierarchy-flattened sightmap data. It is
// pure, serializable data: load one with Load (or a Loader) and read it with the
// ComponentsForURL / ViewForURL / RequestsForURL queries. To match a live
// component tree against it, build a Matcher with NewMatcher(corpus).
type Corpus struct {
	// Memory holds file-level memory entries from every corpus file, in
	// file-path order. The spec activates these per source file ("applies
	// whenever any definition from that file is active"); we don't track
	// which flattened component or view came from which file, so entries
	// are concatenated corpus-wide instead of scoped to their file's
	// definitions. Tighten this if per-file activation is ever needed.
	Memory []string `json:"memory,omitempty"`

	// GlobalComponents is the flat list of globally-defined components
	// (from components.yaml), with children already flattened.
	GlobalComponents []ComponentDef `json:"globals,omitempty"`

	// Definitions is the flat list of file-root `definitions:` (SEP-0019):
	// components addressable by $ref but never matched on their own. Views
	// already carry each referenced definition expanded in place, so matching
	// never consults this list; it exists for validation, lint and search.
	Definitions []ComponentDef `json:"-"`

	// Views contains per-route component lists, with $refs expanded and
	// children flattened.
	Views []ViewDef `json:"views,omitempty"`

	// Requests is the flat list of globally-defined API request definitions
	// (from a file-root `requests:` list). View-scoped requests live on each
	// View instead. Match against an observed network request via
	// RequestsForURL.
	Requests []RequestDef `json:"requests,omitempty"`

	// Messages is the flat list of console-output and exception patterns (from a
	// file-root `messages:` list). There is no view-scoped form.
	Messages []MessageDef `json:"messages,omitempty"`

	// Signals is the flat list of named state predicates (from a file-root
	// `signals:` list) — the Component/View subset of SEP-0007. Resolve one with
	// ResolveSignal / SignalByName. Corpus-root only; no view-scoped form.
	Signals []SignalDef `json:"signals,omitempty"`

	// Environments is the project-wide registry of deploy targets (SEP-0014),
	// merged from every file's root `environments:`. On a name collision the
	// first file by source path wins and later definitions are dropped with an
	// environment-name-collision warning, so each name appears once.
	Environments []EnvironmentDef `json:"environments,omitempty"`

	// SharedOrigins is the project-wide map of origins that are the same in
	// every environment (a file root's `origins:`), merged first-file-wins like
	// Environments. Resolve a name for an environment with ResolveOrigin.
	SharedOrigins map[string]string `json:"origins,omitempty"`

	// loadDiagnostics holds structural problems detected while loading that are
	// no longer visible in the flattened data (e.g. a circular $ref chain, which
	// is expanded away). Validate surfaces these alongside its own checks.
	loadDiagnostics []ValidationError
}

// Access describes the reachability of a view for the reference capture account.
// Status "" or "open" means reachable; "blocked" means gated by a
// flag/permission/plan the account lacks; "needs-data" means ungated but requires
// a content instance to exist.
type Access struct {
	Status string // "", "open", "blocked", or "needs-data"
	Reason string // why it's gated, e.g. "requires admin role" or "enterprise-plan only"
}

// IsOpen reports whether the view is reachable by the reference capture account.
func (a Access) IsOpen() bool {
	return a.Status == "" || a.Status == "open"
}

// ViewDef is a per-URL-pattern view definition from the sightmap corpus.
type ViewDef struct {
	ID         string         `json:"id,omitempty"` // SEP-0020
	Name       string         `json:"name"`
	Route      string         `json:"route,omitempty"`
	Memory     []string       `json:"memory,omitempty"`
	Components []ComponentDef `json:"components,omitempty"`
	Requests   []RequestDef   `json:"requests,omitempty"` // view-scoped API request definitions
	// Tags are open-vocabulary classification labels (SEP-0004). Resolved as a union
	// across every view whose route matches, not only the most-specific winner that
	// supplies identity: see Corpus.TagsForURL.
	Tags []string `json:"tags,omitempty"`
	// Environments and Origins name where this view runs (SEP-0014). Empty
	// means unconstrained. They are metadata for consumers and never narrow
	// ViewForURL, which matches on the route alone.
	Environments []string `json:"environments,omitempty"`
	Origins      []string `json:"origins,omitempty"`
	// Properties are named values read from the matched URL (SEP-0008). A :name
	// segment in Route binds implicitly and needs no entry here; an entry names a
	// query parameter or renames a bound segment.
	Properties []URLPropertyDef `json:"properties,omitempty"`

	// Authoring/tooling fields — kept out of the serialized wire form.
	Stability  string     `json:"-"` // "" (default/active), "stub", or "deferred"
	Access     Access     `json:"-"` // reachability for the reference capture account
	URL        string     `json:"-"` // Representative URL for this view
	Snapshots  []Snapshot `json:"-"` // List of snapshots for this view
	SourceFile string     `json:"-"` // Source YAML filename (without .yaml extension)
}

// URLPropertyDef is a named value a view reads from its matched URL (SEP-0008):
// Extract.From is url.path (a segment bound by a :name in the view's route) or
// url.query (a query-string parameter).
type URLPropertyDef struct {
	ID      string  `json:"id,omitempty"` // SEP-0020
	Name    string  `json:"name"`
	Extract Extract `json:"extract"`
}

// ViewByName returns a pointer to the first View with the given name, or nil.
func (c *Corpus) ViewByName(name string) *ViewDef {
	for i := range c.Views {
		if c.Views[i].Name == name {
			return &c.Views[i]
		}
	}
	return nil
}

// Snapshot represents a named snapshot of a view with optional reproduction notes.
type Snapshot struct {
	ID    string // Stable identity across versions (SEP-0020)
	Name  string // Snapshot name (e.g., "base", "with-modal-open")
	Notes string // Optional notes on how to reproduce this snapshot state
	URL   string // Optional representative URL for this snapshot; falls back to the view's URL
}

// SnapBasename returns the output file basename for this view.
// Uses SourceFile if available (preferred), otherwise lowercases and sanitises the Name.
func (v *ViewDef) SnapBasename() string {
	if v.SourceFile != "" {
		return v.SourceFile
	}
	// Fallback: Sanitise name: lowercase, replace spaces with hyphens, keep only alphanumeric and hyphens.
	s := strings.ToLower(v.Name)
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			b.WriteRune(r)
		} else if r == ' ' || r == '_' {
			b.WriteRune('-')
		}
	}
	if b.Len() == 0 {
		return v.Name
	}
	return b.String()
}

// ComponentsForURL returns the merged flat component list for a given URL:
// view components first, then global components that don't collide on name.
// Returns GlobalComponents only if no view matches.
func (c *Corpus) ComponentsForURL(pageURL string) []ComponentDef {
	return c.ComponentsForView(c.ViewForURL(pageURL))
}

// ComponentsForView returns the merged flat component list for view v, chosen
// some way other than by URL (a native screen has none): v's components first,
// then global components that don't collide on name. A nil v yields
// GlobalComponents.
func (c *Corpus) ComponentsForView(v *ViewDef) []ComponentDef {
	if v == nil {
		return c.GlobalComponents
	}

	// view components first (they win on name collision), then non-colliding globals
	viewNames := make(map[string]bool, len(v.Components))
	for _, vc := range v.Components {
		viewNames[vc.Name] = true
	}

	result := make([]ComponentDef, 0, len(v.Components)+len(c.GlobalComponents))
	result = append(result, v.Components...)
	for _, gc := range c.GlobalComponents {
		if !viewNames[gc.Name] {
			result = append(result, gc)
		}
	}
	return result
}

// AllComponents returns every component definition in the corpus — GlobalComponents,
// file-root Definitions (SEP-0019), and every View's Components — deduped by first-seen name. View lists include $ref-expanded
// globals, so a global reused in a view would otherwise appear twice; the first occurrence
// (global list first, then views in corpus order) wins. Route is not considered — this is
// for a whole-corpus consumer (a linter, a coverage report, an upload payload builder), not
// a per-page match; use ComponentsForURL for a single page's applicable list.
func (c *Corpus) AllComponents() []ComponentDef {
	seen := make(map[string]bool)
	var out []ComponentDef
	add := func(comp ComponentDef) {
		if comp.Name == "" || seen[comp.Name] {
			return
		}
		seen[comp.Name] = true
		out = append(out, comp)
	}
	for _, gc := range c.GlobalComponents {
		add(gc)
	}
	for _, dc := range c.Definitions {
		add(dc)
	}
	for _, v := range c.Views {
		for _, vc := range v.Components {
			add(vc)
		}
	}
	return out
}

// ViewForURL returns the View whose route most specifically matches pageURL's
// path and query conditions (SEP-0025), or nil if no view matches. Specificity
// follows the spec's per-segment scoring (literal > :param > * > **), with each
// query condition scored as the segment it mirrors; when scores tie, the
// first-declared view wins. The returned View is a copy.
func (c *Corpus) ViewForURL(pageURL string) *ViewDef {
	best := c.ViewIndexForURL(pageURL)
	if best < 0 {
		return nil
	}
	v := c.Views[best] // copy so caller doesn't share Corpus internals
	return &v
}

// ViewIndexForURL is the index in Views of the view ViewForURL returns, or
// -1 when none matches: a stable key for what a URL selects (ViewForURL
// returns a fresh copy each call).
func (c *Corpus) ViewIndexForURL(pageURL string) int {
	path, q, ok := splitPageURL(pageURL)
	if !ok {
		return -1
	}

	best := -1
	bestScore := -1
	for i := range c.Views {
		if !matchRouteURL(c.Views[i].Route, path, q) {
			continue
		}
		if s := routeSpecificity(c.Views[i].Route); s > bestScore {
			bestScore = s
			best = i
		}
	}
	return best
}

// TiedViews returns the names of the views that tie for the most specific match
// of pageURL — i.e. share the top specificity score. A result of length >= 2
// means the winning view is decided only by declaration order (an ambiguity that
// depends on the exact URL, so it can't be caught statically). Length 0 or 1
// means no conflict. Names are in declaration order.
func (c *Corpus) TiedViews(pageURL string) []string {
	path, q, ok := splitPageURL(pageURL)
	if !ok {
		return nil
	}
	topScore := -1
	var names []string
	for i := range c.Views {
		if !matchRouteURL(c.Views[i].Route, path, q) {
			continue
		}
		s := routeSpecificity(c.Views[i].Route)
		switch {
		case s > topScore:
			topScore = s
			names = []string{c.Views[i].Name}
		case s == topScore:
			names = append(names, c.Views[i].Name)
		}
	}
	if len(names) < 2 {
		return nil
	}
	return names
}

// MatchRoute reports whether the glob-style route pattern matches path.
// trailing slash is normalized off both sides first (except the root "/"), so
// "/*/projects" matches "/acme/projects/".
//   - literal  matches itself
//   - *        matches exactly one path segment (no slashes)
//   - :param   matches exactly one path segment (like *, but scores higher)
//   - **       a whole "**" segment matches zero or more path segments, so
//     "/admin/**" matches "/admin", "/admin/x", and "/admin/x/y"
//   - a "**" glued into a segment (e.g. "/foo**") is treated as a regular *,
//     matching within that one segment only
//
// A pattern may end in query conditions (PATH?KEY=VALUE&KEY=:name, SEP-0025),
// read against the query string of path ("/profile?section=gift-cards"). A
// path with no query string meets no condition. A fragment ("#...") on path is
// ignored.
//
// A path without a leading slash is a page name (see splitPageURL), not a URL
// path: it is matched as if rooted, so "/Shop" matches "Shop" and
// "/Shop?tab=x" matches "Shop?tab=x". Matching stays case-sensitive.
func MatchRoute(pattern, path string) bool {
	path, _, _ = strings.Cut(path, "#")
	p, rawQuery, _ := strings.Cut(path, "?")
	q, _ := url.ParseQuery(rawQuery)
	return matchRouteURL(pattern, p, q)
}

// matchRoutePath reports whether a route's path part matches a URL path. A path
// that is a page name (see splitPageURL) is rooted first, so "/Shop" matches
// "Shop".
func matchRoutePath(pattern, path string) bool {
	re := regexp.MustCompile(routeToRegex(normalizeRoutePath(pattern)))
	if isPageName(path) {
		path = "/" + path
	}
	return re.MatchString(normalizeRoutePath(path))
}

// splitPageURL splits a page URL into the path to match routes against and the
// query values its conditions read (SEP-0025). A page URL is a page name unless
// it starts with "/" or contains "://". A page name is split as reported, with no
// URL parsing, so that ":", "%" and spaces in a screen name are ordinary
// characters; its fragment is dropped, and what follows its first "?" is its
// query string, exactly as for a URL path. ok is false when a URL does not parse.
func splitPageURL(pageURL string) (path string, q url.Values, ok bool) {
	if !strings.HasPrefix(pageURL, "/") && !strings.Contains(pageURL, "://") {
		name, _, _ := strings.Cut(pageURL, "#")
		name, rawQuery, _ := strings.Cut(name, "?")
		q, _ = url.ParseQuery(rawQuery)
		return name, q, true
	}
	u, err := url.Parse(pageURL)
	if err != nil {
		return "", nil, false
	}
	return u.Path, u.Query(), true
}

// isPageName reports whether path, as returned by splitPageURL, is a page name.
// The empty path (a bare origin) is the root, not a page name.
func isPageName(path string) bool {
	return path != "" && path[0] != '/'
}

// normalizeRoutePath strips a trailing slash from a URL path or route pattern so
// that matching is insensitive to it. The root "/" (or an all-slash/empty path)
// normalizes to "/".
func normalizeRoutePath(p string) string {
	trimmed := strings.TrimRight(p, "/")
	if trimmed == "" {
		return "/"
	}
	return trimmed
}

// routeToRegex converts a normalized route glob pattern into an anchored regexp
// string. It is segment-oriented: the pattern is split on "/", and each segment
// becomes a regex fragment. A whole-segment "**" is a globstar that matches zero
// or more path segments (consuming the slash that would precede them, so
// "/a/**/b" matches "/a/b"); "*" and ":param" each match exactly one segment; any
// other segment is a literal in which a run of "*" (including a glued "**") is an
// in-segment wildcard that never crosses a slash.
func routeToRegex(pattern string) string {
	if pattern == "/" {
		return "^/$"
	}
	var sb strings.Builder
	sb.WriteByte('^')
	for i, seg := range strings.Split(pattern, "/") {
		if i == 0 && seg == "" {
			continue // leading slash
		}
		if seg == "**" {
			// Globstar: zero or more segments, including the leading slash. An
			// empty match collapses with the next segment's slash.
			sb.WriteString("(?:/.*)?")
			continue
		}
		sb.WriteByte('/')
		sb.WriteString(routeSegBody(seg))
	}
	sb.WriteByte('$')
	return sb.String()
}

// routeSegBody converts a single non-globstar route segment (without its leading
// slash) to a regex fragment. A bare "*" or ":param" is one whole segment; inside
// any other segment a run of "*" (including a glued "**") is an in-segment
// wildcard that never crosses a "/".
func routeSegBody(seg string) string {
	if seg == "*" || strings.HasPrefix(seg, ":") {
		return "[^/]+" // exactly one segment
	}
	var sb strings.Builder
	for i := 0; i < len(seg); {
		if seg[i] == '*' {
			for i < len(seg) && seg[i] == '*' { // collapse a run of stars (incl. glued **)
				i++
			}
			sb.WriteString("[^/]*") // in-segment wildcard
			continue
		}
		switch seg[i] {
		case '.', '+', '?', '(', ')', '[', ']', '{', '}', '\\', '|', '^', '$':
			sb.WriteByte('\\')
		}
		sb.WriteByte(seg[i])
		i++
	}
	return sb.String()
}

// routeSpecificity scores a route pattern per the spec's most-specific-wins
// table: literal segments score 3, :param 2, `*` 1, and `**` or empty 0. The
// score is summed over segments; the root route "/" scores 1. Each query
// condition adds the score of the segment it mirrors (SEP-0025): a literal
// value 3, KEY=:name 2, KEY=* 1.
func routeSpecificity(pattern string) int {
	p, rawQuery, hasQuery := splitRoute(pattern)
	score := pathSpecificity(p)
	if hasQuery {
		conds, _ := parseRouteQuery(rawQuery)
		for _, c := range conds {
			score += c.score()
		}
	}
	return score
}

func pathSpecificity(pattern string) int {
	pattern = normalizeRoutePath(pattern)
	if pattern == "/" {
		return 1
	}
	score := 0
	for _, seg := range strings.Split(pattern, "/") {
		switch {
		case seg == "" || seg == "**":
			// 0
		case seg == "*":
			score++
		case strings.HasPrefix(seg, ":"):
			score += 2
		default:
			score += 3
		}
	}
	return score
}

// TagsForURL returns the union of tags across EVERY view whose route matches
// pageURL, deduplicated and lexicographically sorted. Nil when none carry tags.
//
// This is deliberately not ViewForURL's rule. Identity is most-specific-wins, but
// SEP-0004 resolves tags as a union across every applicable definition, so that a
// broad tagged view is never shadowed by a narrower untagged one that happens to
// win identity. Matching follows TiedViews: same parse, same path normalization,
// so all three agree on trailing slashes and param segments.
func (c *Corpus) TagsForURL(pageURL string) []string {
	path, q, ok := splitPageURL(pageURL)
	if !ok {
		return nil
	}
	seen := map[string]bool{}
	var out []string
	for i := range c.Views {
		if !matchRouteURL(c.Views[i].Route, path, q) {
			continue
		}
		for _, t := range c.Views[i].Tags {
			if t == "" || seen[t] {
				continue
			}
			seen[t] = true
			out = append(out, t)
		}
	}
	sort.Strings(out)
	return out
}
