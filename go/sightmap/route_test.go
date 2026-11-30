package sightmap_test

import (
	"testing"

	"github.com/sightmap/sightmap/go/sightmap"
)

// ---- Route matching: trailing slashes + :param ------------------------------

func TestMatchRouteTrailingSlash(t *testing.T) {
	cases := []struct {
		pattern, path string
		want          bool
	}{
		// Trailing slash on the path (the common real-app case) must not defeat
		// a slash-free pattern, and vice versa.
		{"/*/projects", "/acme/projects/", true},
		{"/*/projects", "/acme/projects", true},
		{"/*/projects/", "/acme/projects", true},
		{"/*/projects/", "/acme/projects/", true},
		{"/settings", "/settings/", true},
		{"/settings/", "/settings", true},
		// Root is never stripped to empty.
		{"/", "/", true},
		{"/", "", true},
		// :param matches a single segment, like *.
		{"/api/users/:id/orders", "/api/users/42/orders", true},
		{"/api/users/:id/orders", "/api/users/42/orders/", true},
		{"/api/users/:id", "/api/users/42/extra", false},
		// Single-segment wildcard still doesn't cross a slash.
		{"/users/*", "/users/42/edit", false},
		{"/users/*", "/users/42", true},
	}
	for _, tc := range cases {
		if got := sightmap.MatchRoute(tc.pattern, tc.path); got != tc.want {
			t.Errorf("MatchRoute(%q, %q) = %v, want %v", tc.pattern, tc.path, got, tc.want)
		}
	}
}

// ---- Route matching: slashless page names ----------------------------------

// Native apps report a page name as their page URL: no scheme and no leading
// slash, such as a view-controller name. It is matched as if rooted, and stays
// case-sensitive like any other path.
func TestMatchRoutePageName(t *testing.T) {
	cases := []struct {
		pattern, path string
		want          bool
	}{
		{"/App.ProductViewController", "App.ProductViewController", true},
		{"/*ProductViewController", "App.ProductViewController", true},
		{"/*", "App.ProductViewController", true},
		{"/**/App.ProductViewController", "App.ProductViewController", true},
		{"/App", "App.ProductViewController", false},
		{"/", "App.ProductViewController", false},
		{"/Shop", "Shop", true},
		{"/Shop", "Shop/", true},
		{"/Shop/:id", "Shop/42", true},
		{"/shop", "Shop", false},
		{"/Shop", "shop", false},
		{"/Shop", "SHOP", false},
		{"/Shop", "Cart", false},
		{"/Shop", "Shopping", false},
		// A rooted path is a URL path, matched the same way.
		{"/Shop", "/Shop", true},
		{"/shop", "/Shop", false},
		// SEP-0025 query conditions read a page name's query string as a URL's.
		{"/Shop?tab=x", "Shop?tab=x", true},
		{"/Shop?tab=x", "Shop?tab=x#top", true},
		{"/Shop?tab=x", "Shop?tab=y", false},
		{"/Shop?tab=x", "Shop", false},
		{"/Shop?tab=:t", "Shop?tab=y", true},
		{"/Shop?tab=x", "/Shop?tab=x", true},
		{"/Shop", "Shop?tab=x", true},
	}
	for _, tc := range cases {
		if got := sightmap.MatchRoute(tc.pattern, tc.path); got != tc.want {
			t.Errorf("MatchRoute(%q, %q) = %v, want %v", tc.pattern, tc.path, got, tc.want)
		}
	}
}

// A page URL without a leading "/" or a scheme separator is a page name taken
// as reported, so characters that would change how a URL parses (":", "%", a
// space) are ordinary characters in it.
func TestViewForURLPageName(t *testing.T) {
	c := &sightmap.Corpus{
		Views: []sightmap.ViewDef{
			{Name: "Product", Route: "/App.ProductViewController"},
			{Name: "Shop", Route: "/Shop"},
			{Name: "ShopTab", Route: "/Shop?tab=x"},
			{Name: "ShopCart", Route: "/Shop:Cart"},
			{Name: "Discount", Route: "/50% off"},
			{Name: "Cart", Route: "/Shopping Cart"},
			{Name: "Any", Route: "/*ViewController"},
			{Name: "Root", Route: "/"},
		},
	}
	cases := []struct {
		url, want string
	}{
		{"App.ProductViewController", "Product"},
		{"App.HomeViewController", "Any"},
		{"App.Unrelated", ""},
		{"SHOP", ""},
		{"shop", ""},
		{"Shop?tab=1#top", "Shop"},
		// A query condition reads the page name's query string, and the more
		// specific view wins although the broader one is declared first.
		{"Shop?tab=x", "ShopTab"},
		{"Shop?tab=x#top", "ShopTab"},
		{"Shop?tab=y", "Shop"},
		{"Shop?other=x", "Shop"},
		{"/Shop?tab=x", "ShopTab"},
		{"Shop:Cart?tab=x", "ShopCart"},
		{"Shop:Cart", "ShopCart"},
		{"50% off", "Discount"},
		{"Shopping Cart", "Cart"},
		{"/Shop", "Shop"},
		{"/shop", ""},
		{"https://example.com/Shop", "Shop"},
		{"https://example.com/shop", ""},
		{"https://example.com", "Root"},
		{"", "Root"},
	}
	for _, tc := range cases {
		got := ""
		if v := c.ViewForURL(tc.url); v != nil {
			got = v.Name
		}
		if got != tc.want {
			t.Errorf("ViewForURL(%q) = %q, want %q", tc.url, got, tc.want)
		}
	}
}

// ---- Route matching: ** globstar semantics ----------------------------------

func TestMatchRouteGlobstar(t *testing.T) {
	cases := []struct {
		pattern, path string
		want          bool
	}{
		// A whole "**" segment matches zero or more segments, including the
		// parent itself (the spec's stated behaviour).
		{"/admin/**", "/admin", true},
		{"/admin/**", "/admin/", true},
		{"/admin/**", "/admin/users", true},
		{"/admin/**", "/admin/users/42/edit", true},
		{"/admin/**", "/adminx", false}, // ** is segment-bounded, not a bare prefix
		{"/admin/**", "/other", false},
		// Interior globstar matches zero or more segments between literals.
		{"/a/**/b", "/a/b", true},
		{"/a/**/b", "/a/x/b", true},
		{"/a/**/b", "/a/x/y/b", true},
		{"/a/**/b", "/a/b/c", false},
		// Leading globstar.
		{"/**/foo", "/foo", true},
		{"/**/foo", "/x/y/foo", true},
		// Bare "/**" matches any path, including the root.
		{"/**", "/", true},
		{"/**", "/anything/at/all", true},
		// A "**" glued into a segment is a regular *, matching within one segment
		// only (it does not cross a slash).
		{"/messages**", "/messages", true},
		{"/messages**", "/messages-archive", true},
		{"/messages**", "/messages/compose", false},
	}
	for _, tc := range cases {
		if got := sightmap.MatchRoute(tc.pattern, tc.path); got != tc.want {
			t.Errorf("MatchRoute(%q, %q) = %v, want %v", tc.pattern, tc.path, got, tc.want)
		}
	}
}

// ---- View resolution: most specific wins ------------------------------------

func TestViewForURLMostSpecificWins(t *testing.T) {
	// Declaration order deliberately puts the GENERIC route first so a
	// first-match implementation would pick the wrong view.
	c := &sightmap.Corpus{
		Views: []sightmap.ViewDef{
			{Name: "Generic", Route: "/users/*"},
			{Name: "Specific", Route: "/users/me"},
			{Name: "Param", Route: "/users/:id/edit"},
			{Name: "Tree", Route: "/admin/**"},
			{Name: "Root", Route: "/"},
		},
	}

	cases := []struct {
		url, want string
	}{
		{"/users/me", "Specific"},   // literal beats /users/*
		{"/users/42", "Generic"},    // only /users/* matches
		{"/users/42/edit", "Param"}, // :param route matches a 3rd segment
		{"/admin/foo/bar", "Tree"},  // ** depth
		{"/", "Root"},               // root scores 1, beats nothing else here
		{"/users/me/", "Specific"},  // trailing slash normalized
		{"/nope/nowhere", ""},       // no match
	}
	for _, tc := range cases {
		v := c.ViewForURL(tc.url)
		got := ""
		if v != nil {
			got = v.Name
		}
		if got != tc.want {
			t.Errorf("ViewForURL(%q) = %q, want %q", tc.url, got, tc.want)
		}
	}
}

// TestViewForURLTieBreakDeclarationOrder verifies that equally specific routes
// resolve to the first-declared view.
func TestViewForURLTieBreakDeclarationOrder(t *testing.T) {
	c := &sightmap.Corpus{
		Views: []sightmap.ViewDef{
			{Name: "First", Route: "/a/*"},
			{Name: "Second", Route: "/*/b"},
		},
	}
	if v := c.ViewForURL("/a/b"); v == nil || v.Name != "First" {
		got := "<nil>"
		if v != nil {
			got = v.Name
		}
		t.Errorf("ViewForURL(/a/b) = %q, want First (declaration-order tiebreak)", got)
	}
}

// TestViewForURLMixedWildcardSegmentScoresAsLiteral pins the spec rule that a
// segment mixing literal text with a wildcard scores 3, so a suffix catch-all
// ties an exact route and declaration order decides.
func TestViewForURLMixedWildcardSegmentScoresAsLiteral(t *testing.T) {
	const url = "/account-settings"
	exact := sightmap.ViewDef{Name: "AccountSettings", Route: url}
	catchAll := sightmap.ViewDef{Name: "AnySettings", Route: "/*-settings"}

	cases := []struct {
		name  string
		views []sightmap.ViewDef
		want  string
	}{
		{"exact declared first", []sightmap.ViewDef{exact, catchAll}, "AccountSettings"},
		{"catch-all declared first", []sightmap.ViewDef{catchAll, exact}, "AnySettings"},
	}
	for _, tc := range cases {
		c := &sightmap.Corpus{Views: tc.views}
		got := ""
		if v := c.ViewForURL(url); v != nil {
			got = v.Name
		}
		if got != tc.want {
			t.Errorf("%s: ViewForURL(%q) = %q, want %q", tc.name, url, got, tc.want)
		}
	}
}
