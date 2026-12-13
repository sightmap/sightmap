package sightmap_test

import (
	"reflect"
	"testing"

	"github.com/sightmap/sightmap/go/sightmap"
)

func reqNames(defs []sightmap.RequestDef) []string {
	names := make([]string, len(defs))
	for i, d := range defs {
		names[i] = d.Name
	}
	return names
}

func TestRequestsForURL(t *testing.T) {
	corpus := &sightmap.Corpus{
		Requests: []sightmap.RequestDef{
			{Name: "SearchFlights", Route: "/api/flights/search", Method: "POST"},
			{Name: "AnyFlights", Route: "/api/flights/**"}, // no method -> any method
			{Name: "GetUser", Route: "/api/users/:id", Method: "GET"},
		},
		Views: []sightmap.ViewDef{
			{Name: "Admin", Route: "/admin", Requests: []sightmap.RequestDef{
				{Name: "AdminPing", Route: "/api/flights/search", Method: "GET"},
			}},
		},
	}

	cases := []struct {
		name        string
		url, method string
		want        []string
	}{
		// All matches apply: the exact-route POST and the globstar both fire;
		// globals come before view-scoped defs.
		{"exact + globstar", "https://x.test/api/flights/search", "POST", []string{"SearchFlights", "AnyFlights"}},
		// GET excludes the POST-only def but keeps the method-less globstar and
		// the view-scoped GET def.
		{"method filter", "https://x.test/api/flights/search", "GET", []string{"AnyFlights", "AdminPing"}},
		// An empty method argument matches every route hit regardless of method.
		{"any method", "https://x.test/api/flights/search", "", []string{"SearchFlights", "AnyFlights", "AdminPing"}},
		{"param segment", "https://x.test/api/users/42", "GET", []string{"GetUser"}},
		{"param is one segment only", "https://x.test/api/users/42/orders", "GET", nil},
		{"query/fragment/trailing-slash ignored", "https://x.test/api/flights/search/?q=1#f", "POST", []string{"SearchFlights", "AnyFlights"}},
		{"method match is case-insensitive", "https://x.test/api/flights/search", "post", []string{"SearchFlights", "AnyFlights"}},
		{"no route match", "https://x.test/nope", "GET", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := reqNames(corpus.RequestsForURL(tc.url, tc.method))
			if len(got) == 0 && len(tc.want) == 0 {
				return
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("RequestsForURL(%q, %q) = %v, want %v", tc.url, tc.method, got, tc.want)
			}
		})
	}
}

func TestRequestsByName(t *testing.T) {
	corpus := &sightmap.Corpus{
		Requests: []sightmap.RequestDef{
			{Name: "AddTodo", Route: "/api/todos", Method: "POST"},
			{Name: "ListTodos", Route: "/api/todos", Method: "GET"},
		},
		Views: []sightmap.ViewDef{
			{Name: "Home", Route: "/", Requests: []sightmap.RequestDef{{Name: "ListTodos", Route: "/api/todos?done=:d", Method: "GET"}}},
		},
	}
	if got := reqNames(corpus.RequestsByName("AddTodo")); !reflect.DeepEqual(got, []string{"AddTodo"}) {
		t.Errorf("AddTodo = %v", got)
	}
	// A name declared globally and in a view yields both, globals first.
	got := corpus.RequestsByName("ListTodos")
	if len(got) != 2 || got[0].Route != "/api/todos" || got[1].Route != "/api/todos?done=:d" {
		t.Errorf("ListTodos = %+v, want the global def then the view's", got)
	}
	if got := corpus.RequestsByName("Nope"); len(got) != 0 {
		t.Errorf("Nope = %+v, want none", got)
	}
}

// A def held on its own matches by the rule RequestsForURL applies to a corpus.
func TestRequestDefMatches(t *testing.T) {
	post := sightmap.RequestDef{Name: "AddTodo", Route: "/api/todos/:id", Method: "POST"}
	any := sightmap.RequestDef{Name: "Any", Route: "/api/**"}
	cases := []struct {
		def         sightmap.RequestDef
		url, method string
		want        bool
	}{
		{post, "http://x.test/api/todos/7", "POST", true},
		{post, "http://x.test/api/todos/7", "post", true},
		{post, "http://x.test/api/todos/7/", "POST", true},
		{post, "http://x.test/api/todos/7?x=1#f", "POST", true},
		{post, "http://x.test/api/todos/7", "GET", false},
		{post, "http://x.test/api/todos/7/notes", "POST", false},
		{any, "http://x.test/api/a/b", "DELETE", true},
		{any, "http://x.test/other", "GET", false},
		{sightmap.RequestDef{Route: "/api/todos?done=true"}, "http://x.test/api/todos?done=true", "GET", true},
		{sightmap.RequestDef{Route: "/api/todos?done=true"}, "http://x.test/api/todos?done=false", "GET", false},
	}
	for _, tc := range cases {
		if got := tc.def.Matches(tc.url, tc.method); got != tc.want {
			t.Errorf("%+v.Matches(%q, %q) = %v, want %v", tc.def, tc.url, tc.method, got, tc.want)
		}
	}
	// It is the same rule as RequestsForURL, not a second one.
	corpus := &sightmap.Corpus{Requests: []sightmap.RequestDef{post, any}}
	for _, tc := range cases[:4] {
		want := len(corpus.RequestsForURL(tc.url, tc.method)) > 0
		if got := post.Matches(tc.url, tc.method) || any.Matches(tc.url, tc.method); got != want {
			t.Errorf("Matches vs RequestsForURL disagree on %q %q", tc.url, tc.method)
		}
	}
}

func TestRouteError(t *testing.T) {
	if err := sightmap.RouteError("/api/todos/:id"); err != nil {
		t.Errorf("plain route: %v", err)
	}
	if err := sightmap.RouteError("/api/todos?done=:d"); err != nil {
		t.Errorf("valid query route: %v", err)
	}
	if err := sightmap.RouteError("/api/todos?=x"); err == nil {
		t.Error("malformed query condition accepted")
	}
}
