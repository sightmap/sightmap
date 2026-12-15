// Component-query resolution for the interaction subcommands. Lets click/fill/
// hover/scroll target an element by its sightmap identity (component name +
// extracted properties + descendant chain) instead of an ephemeral probe id.
package main

import (
	"context"
	"fmt"
	"slices"

	"github.com/sightmap/sightmap/go/browser"
	"github.com/sightmap/sightmap/go/compquery"
	"github.com/sightmap/sightmap/go/match"
	"github.com/sightmap/sightmap/go/sightmap"
)

// looksLikeProbeID reports whether arg is a probe id (digits, optionally with
// frame prefixes like "1_5") rather than a component query. Component queries
// always contain a letter or '[', so this cleanly disambiguates the two.
func looksLikeProbeID(arg string) bool {
	if arg == "" {
		return false
	}
	for i := 0; i < len(arg); i++ {
		c := arg[i]
		if (c < '0' || c > '9') && c != '_' {
			return false
		}
	}
	return true
}

// resolveTarget resolves an interaction target that may be either a probe id or
// a component query, returning a node with current bounds ready to act on.
func resolveTarget(ctx context.Context, conn *browser.CDPConn, sightmapDir, arg string) (*sightmap.ComponentNode, error) {
	if looksLikeProbeID(arg) {
		return resolveNode(ctx, conn, arg)
	}
	return resolveComponentQuery(ctx, conn, sightmapDir, arg)
}

// resolveTargetPair resolves two interaction targets (a drag's source and its
// drop target) that are probe ids or component queries. Two queries are
// resolved from ONE extraction: extracting again reassigns every
// data-sightmap-id, which would invalidate the first node's id before the
// second is found. Mixing a probe id with a query is refused for the same
// reason: the id would be stale by the time the query's extraction ran.
func resolveTargetPair(ctx context.Context, conn *browser.CDPConn, sightmapDir, a, b string) (*sightmap.ComponentNode, *sightmap.ComponentNode, error) {
	aID, bID := looksLikeProbeID(a), looksLikeProbeID(b)
	switch {
	case aID && bID:
		na, err := resolveNode(ctx, conn, a)
		if err != nil {
			return nil, nil, err
		}
		nb, err := resolveNode(ctx, conn, b)
		return na, nb, err
	case aID || bID:
		return nil, nil, fmt.Errorf("give both %q and %q as probe ids or both as component queries: resolving a query re-probes the page and invalidates probe ids", a, b)
	}
	qa, err := compquery.ParseQuery(a)
	if err != nil {
		return nil, nil, err
	}
	qb, err := compquery.ParseQuery(b)
	if err != nil {
		return nil, nil, err
	}
	root, matches, props, err := extractMatchedComponents(ctx, conn, sightmapDir)
	if err != nil {
		return nil, nil, err
	}
	na, err := compquery.Resolve(root, matches, props, qa)
	if err != nil {
		return nil, nil, err
	}
	nb, err := compquery.Resolve(root, matches, props, qb)
	return na, nb, err
}

// resolveComponentQuery extracts the live component tree once, applies the
// sightmap, projects the matches' resolved properties, and resolves the query
// to a single node. Everything happens within one extraction, so the returned
// node's bounds are fresh and no id crosses a call boundary — the atomic
// resolve+act that fixes the dynamic-page race.
func resolveComponentQuery(ctx context.Context, conn *browser.CDPConn, sightmapDir, queryStr string) (*sightmap.ComponentNode, error) {
	q, err := compquery.ParseQuery(queryStr)
	if err != nil {
		return nil, err
	}
	root, matches, props, err := extractMatchedComponents(ctx, conn, sightmapDir)
	if err != nil {
		return nil, err
	}
	return compquery.Resolve(root, matches, props, q)
}

// componentPresent reports whether queryStr matches at least one node on the
// live page. It shares resolveComponentQuery's extract→match→project pipeline
// but decides presence with compquery.Present instead of the single-node
// Resolve, so a query that matches several nodes counts as present rather than
// failing with an ambiguity error. This is what `wait-for --component` needs
// (presence, not a single target); the interaction commands keep the strict
// Resolve via resolveComponentQuery.
func componentPresent(ctx context.Context, conn *browser.CDPConn, sightmapDir string, q *compquery.Query) (bool, error) {
	root, matches, props, err := extractMatchedComponents(ctx, conn, sightmapDir)
	if err != nil {
		return false, err
	}
	return compquery.Present(root, matches, props, q), nil
}

// extractMatchedComponents pulls the live component tree, applies the corpus at
// sightmapDir, and projects the matches' resolved properties — the shared front
// half of every component-query resolution (the interaction commands' strict
// resolve and wait-for's presence check). It returns everything the compquery
// engine consumes: the tree root, the node→match map, and the id-keyed property
// values.
func extractMatchedComponents(ctx context.Context, conn *browser.CDPConn, sightmapDir string) (
	*sightmap.ComponentNode,
	map[*sightmap.ComponentNode]*sightmap.ComponentMatch,
	map[string]map[string]string,
	error,
) {
	p, err := extractMatchedPage(ctx, conn, sightmapDir)
	if err != nil {
		return nil, nil, nil, err
	}
	return p.root, p.matches, p.props, nil
}

// matchedPage is one extraction of the live page with the corpus applied. It
// keeps the matcher and URL so a caller that needs the privacy of a node no
// component names (a control inside a component) can ask for it.
type matchedPage struct {
	root    *sightmap.ComponentNode
	matches map[*sightmap.ComponentNode]*sightmap.ComponentMatch
	props   map[string]map[string]string

	matcher *match.Matcher
	url     string
	privacy map[*sightmap.ComponentNode]string                  // resolved on first use
	parents map[*sightmap.ComponentNode]*sightmap.ComponentNode // resolved on first use
}

// ancestorState is one matched component above a match: its name and corpus
// properties.
type ancestorState struct {
	Component string
	Props     map[string]string
}

// ancestorsOf lists the matched components above n, outermost first: the
// chain a query's descendant parts (`Row[group=a] Icon`) are matched
// against. It stops at the document of a child frame, as the query does.
func (p *matchedPage) ancestorsOf(n *sightmap.ComponentNode) []ancestorState {
	if p.parents == nil {
		p.parents = map[*sightmap.ComponentNode]*sightmap.ComponentNode{}
		var walk func(x *sightmap.ComponentNode)
		walk = func(x *sightmap.ComponentNode) {
			for _, c := range x.Children {
				p.parents[c] = x
				walk(c)
			}
		}
		walk(p.root)
	}
	var out []ancestorState
	for cur := n; cur != nil && !cur.IsFrameRoot(); {
		cur = p.parents[cur]
		if cur == nil {
			break
		}
		if m := p.matches[cur]; m != nil {
			out = append(out, ancestorState{Component: m.Name, Props: p.props[cur.Id]})
		}
		if cur.IsFrameRoot() {
			break
		}
	}
	slices.Reverse(out)
	return out
}

// privacyOf is the effective privacy directive of n ("block", "mask", "unmask"
// or ""), whether or not a component names it.
func (p *matchedPage) privacyOf(n *sightmap.ComponentNode) string {
	if m := p.matches[n]; m != nil {
		return m.Privacy
	}
	if p.privacy == nil {
		p.privacy = p.matcher.Privacy(p.root, p.url)
	}
	return p.privacy[n]
}

func extractMatchedPage(ctx context.Context, conn *browser.CDPConn, sightmapDir string) (*matchedPage, error) {
	page, err := conn.DefaultPage()
	if err != nil {
		return nil, fmt.Errorf("resolve query: %w", err)
	}
	root, err := browser.ExtractComponents(ctx, page)
	if err != nil {
		return nil, fmt.Errorf("resolve query: extract: %w", err)
	}
	pageURL, err := browser.GetURL(ctx, conn)
	if err != nil {
		return nil, fmt.Errorf("resolve query: get URL: %w", err)
	}

	corpus, err := sightmap.Load(sightmapDir)
	if err != nil {
		return nil, fmt.Errorf("resolve query: load corpus: %w", err)
	}
	matcher := match.NewMatcher(corpus)
	matches := matcher.Match(root, pageURL)
	if len(matches) == 0 {
		return nil, fmt.Errorf(
			"resolve query: no sightmap components matched the page (need a corpus in %s)", sightmapDir)
	}
	return &matchedPage{root: root, matches: matches, props: queryPropertyValues(matches), matcher: matcher, url: pageURL}, nil
}

// queryPropertyValues projects each match's resolved properties (populated
// offline by the matcher, SEP-0010) into the node-id → (name → value) map the
// component-query engine consumes. Shared by resolveComponentQuery and
// prepareBoundsQuery.
func queryPropertyValues(
	matches map[*sightmap.ComponentNode]*sightmap.ComponentMatch,
) map[string]map[string]string {
	out := make(map[string]map[string]string)
	for node, m := range matches {
		if m == nil || len(m.Properties) == 0 {
			continue
		}
		pm := make(map[string]string, len(m.Properties))
		for _, pv := range m.Properties {
			pm[pv.Name] = pv.Value
		}
		out[node.Id] = pm
	}
	return out
}
