package sightmap

import (
	"net/url"
	"strings"
)

// RequestDef is a named API endpoint from the sightmap corpus. It classifies an
// observed network request by matching that request's route (a glob pattern)
// and optional method. Requests may be declared globally (a file-root
// `requests:` list) or scoped to a view; either way they are matched by their
// own route against the observed request URL, not by the page's view.
//
// Per the spec, request matching is "all matches apply": every RequestDef whose
// route (and optional method) matches contributes to the enriched output —
// there is no single winner, unlike view matching (most-specific-wins).
//
// It is named on the rule side of the corpus (a RequestDef classifies an
// observed request) so the Request/Response payload fields read naturally; the
// sibling View / component definition types are regularized onto the same
// convention separately.
type RequestDef struct {
	ID          string               `json:"id,omitempty"` // SEP-0020
	Name        string               `json:"name"`
	Route       string               `json:"route,omitempty"`  // glob pattern; express-style ":param" segments match one segment
	Method      string               `json:"method,omitempty"` // optional HTTP method filter; "" matches any method
	Description string               `json:"description,omitempty"`
	Source      string               `json:"source,omitempty"`
	Request     *Payload             `json:"request,omitempty"`  // expected request payload shape
	Response    *Payload             `json:"response,omitempty"` // expected response payload shape
	Headers     []string             `json:"headers,omitempty"`  // notable header names to highlight
	Memory      []string             `json:"memory,omitempty"`   // request-level memory entries
	Tags        []string             `json:"tags,omitempty"`     // open-vocabulary labels (SEP-0004)
	Properties  []RequestPropertyDef `json:"properties,omitempty"`
	// Environments and Origins name where this endpoint runs (SEP-0014). They
	// never narrow RequestsForURL. Origins are not inherited from an enclosing
	// view; for environments, see RequestEnvironments.
	Environments []string `json:"environments,omitempty"`
	Origins      []string `json:"origins,omitempty"`
}

// RequestPropertyDef declares a named value to extract from a live request/response
// pair (SEP-0005, spelled per SEP-0017). Extract.From names the root to read (one of
// RequestPropertySources); Extract.Path selects a value within it: a dot-separated
// object-key path for a body (a numeric segment indexes an array; a literal dot or
// backslash in a key is escaped "\." / "\\", see SplitFieldPath), or a header name,
// matched case-insensitively and required, for headers. Extract.Pattern optionally
// refines what Path resolved, or scans the raw body text when Path is absent.
//
// Extraction is a live-traffic concern: these declarations name where a value
// lives, and a consumer observing real traffic resolves them. A tool working
// from static corpus definitions alone treats every property as
// declared-but-unavailable rather than an error.
type RequestPropertyDef struct {
	ID      string  `json:"id,omitempty"` // SEP-0020
	Name    string  `json:"name"`
	Extract Extract `json:"extract"`
}

// RequestPropertySources is the closed set of roots a RequestPropertyDef.Source
// may name (SEP-0005 §Extraction root).
var RequestPropertySources = []string{"req.body", "rsp.body", "req.headers", "rsp.headers"}

// ReservedRequestPropertyNames are the already-structured identity fields of a
// request. A consumer may reference these wherever a property name is expected
// without any properties: declaration, so declaring a property under one of
// these names shadows the HTTP identity and makes it unreachable. Validation
// warns on that shadowing; see checkRequestProperties.
var ReservedRequestPropertyNames = []string{"status", "method", "duration"}

// Payload is the expected shape of a request or response body. The field list
// is advisory and not exhaustive — extra fields on the wire are not rejected.
type Payload struct {
	Fields []Field `json:"fields,omitempty"`
}

// Field is one expected field in a Payload. Type and Description are free-text.
type Field struct {
	ID          string `json:"id,omitempty"` // SEP-0020
	Name        string `json:"name"`
	Type        string `json:"type,omitempty"`
	Description string `json:"description,omitempty"`
}

// RequestsForURL returns every RequestDef whose route matches requestURL and
// whose method matches. An empty RequestDef.Method matches any method; an empty
// method argument matches any RequestDef. requestURL is the observed network
// request's URL (the API endpoint being called), NOT the page URL; its
// fragment is ignored, its query string is read only by a route's query
// conditions (SEP-0025), and trailing slashes are normalized away.
//
// Global requests are returned first (corpus-file order), then view-scoped
// requests in view-declaration order. All matches apply — there is no winner.
func (c *Corpus) RequestsForURL(requestURL, method string) []RequestDef {
	path, q, ok := splitPageURL(requestURL)
	if !ok {
		return nil
	}

	var out []RequestDef
	appendMatches := func(defs []RequestDef) {
		for _, rd := range defs {
			if rd.matches(path, q, method) {
				out = append(out, rd)
			}
		}
	}

	appendMatches(c.Requests)
	for i := range c.Views {
		appendMatches(c.Views[i].Requests)
	}
	return out
}

// Matches reports whether the observed request (requestURL, method) is one this
// RequestDef names: the rule RequestsForURL applies to every def in a corpus,
// for a def held on its own (a consumer that acts on one request, such as an
// interception rule, has a def and no corpus).
func (d RequestDef) Matches(requestURL, method string) bool {
	path, q, ok := splitPageURL(requestURL)
	return ok && d.matches(path, q, method)
}

func (d RequestDef) matches(path string, q url.Values, method string) bool {
	if !matchRouteURL(d.Route, path, q) {
		return false
	}
	return d.Method == "" || method == "" || strings.EqualFold(d.Method, method)
}

// RequestsByName returns every RequestDef called name, global requests first
// (corpus-file order), then view-scoped ones in view-declaration order. A name
// is not required to be unique: one endpoint may be declared in several views.
func (c *Corpus) RequestsByName(name string) []RequestDef {
	var out []RequestDef
	for _, rd := range c.Requests {
		if rd.Name == name {
			out = append(out, rd)
		}
	}
	for i := range c.Views {
		for _, rd := range c.Views[i].Requests {
			if rd.Name == name {
				out = append(out, rd)
			}
		}
	}
	return out
}
