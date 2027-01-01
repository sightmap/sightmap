package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestStorageRefs(t *testing.T) {
	got := storageRefs("app.prefs.sort")
	want := []storageRef{{"app.prefs.sort", ""}, {"app.prefs", "sort"}, {"app", "prefs.sort"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("storageRefs = %v, want %v", got, want)
	}
	if keys := storageKeys("a.b", "a.c"); !reflect.DeepEqual(keys, []string{"a.b", "a", "a.c"}) {
		t.Errorf("storageKeys = %v", keys)
	}
}

// A name with an empty segment is only ever the exact key: `draft.` must not fall
// back to key `draft` with an empty path, which resolves to draft's whole value.
func TestStorageRefsEmptySegments(t *testing.T) {
	cases := []struct {
		name string
		want []storageRef
	}{
		{"draft.", []storageRef{{"draft.", ""}}},
		{".draft", []storageRef{{".draft", ""}}},
		{"a..b", []storageRef{{"a..b", ""}, {"a.", "b"}}},
		{"a.b.", []storageRef{{"a.b.", ""}}},
		{"a.b.c", []storageRef{{"a.b.c", ""}, {"a.b", "c"}, {"a", "b.c"}}},
	}
	for _, c := range cases {
		if got := storageRefs(c.name); !reflect.DeepEqual(got, c.want) {
			t.Errorf("storageRefs(%q) = %v, want %v", c.name, got, c.want)
		}
	}
	r := &storageRead{Kind: "localStorage", Keys: []string{"draft"}, Values: map[string]string{"draft": "whole value"}}
	if v, ref, ok := r.resolve("draft."); ok {
		t.Errorf(`resolve("draft.") = %q from %v, want nothing: only "draft" is stored`, v, ref)
	}
	if got, want := r.describe("draft."), `no localStorage "draft." (keys: draft)`; got != want {
		t.Errorf(`describe("draft.") = %q, want %q`, got, want)
	}
	// The key actually named draft. is found.
	r.Values["draft."] = "dotted"
	if v, _, ok := r.resolve("draft."); !ok || v != "dotted" {
		t.Errorf(`resolve("draft.") with that key stored = %q, %v`, v, ok)
	}
}

func TestStorageResolve(t *testing.T) {
	r := &storageRead{Kind: "localStorage", Keys: []string{"app.draft", "prefs", "theme"}, Values: map[string]string{
		"app.draft":  "hello",
		"prefs":      `{"sort":{"order":"desc"},"cols":["a","b"],"on":true}`,
		"theme":      "dark",
		"prefs.sort": "exact key beats a path into prefs",
	}}
	cases := []struct {
		name, want string
		ok         bool
	}{
		{"theme", "dark", true},
		{"app.draft", "hello", true}, // a key with a dot
		{"prefs.sort.order", "desc", true},
		{"prefs.cols.1", "b", true},
		{"prefs.on", "true", true},
		{"prefs.sort", "exact key beats a path into prefs", true},
		{"prefs.nope", "", false},
		{"missing", "", false},
		{"theme.deeper", "", false}, // dark is not JSON
	}
	for _, c := range cases {
		v, _, ok := r.resolve(c.name)
		if ok != c.ok || v != c.want {
			t.Errorf("resolve(%q) = %q, %v; want %q, %v", c.name, v, ok, c.want, c.ok)
		}
	}
	for name, want := range map[string]string{
		"missing":    `no localStorage "missing" (keys: app.draft, prefs, theme)`,
		"prefs.nope": `localStorage prefs = "{\"sort\":{\"order\":\"desc\"},\"cols\":[\"a\",\"b\"],\"on\":true}", with no .nope`,
		"theme":      `localStorage theme = "dark"`,
		"prefs.on":   `localStorage prefs .on = "true"`,
	} {
		if got := r.describe(name); got != want {
			t.Errorf("describe(%q) = %q, want %q", name, got, want)
		}
	}
	empty := &storageRead{Kind: "sessionStorage"}
	if got := empty.describe("x"); got != `no sessionStorage "x" (it is empty)` {
		t.Errorf("describe on empty = %q", got)
	}
}

const storageFixture = `<!doctype html><title>t</title><body>
<button data-component="Save" onclick="localStorage.setItem('app.draft', 'saved text');
  localStorage.setItem('prefs', JSON.stringify({sort: {order: 'desc'}, cols: ['a', 'b']}));
  sessionStorage.setItem('wizard', '2')">save</button>
<button data-component="Clear" onclick="localStorage.removeItem('app.draft')">clear</button>
<button data-component="Proto" onclick="localStorage.setItem('__proto__', 'own'); localStorage.setItem('draft', 'x')">proto</button>
</body>`

func TestStorageRealPage(t *testing.T) {
	s := newE2ESession(t, staticSite(storageFixture), corpusOf("Save", "Clear", "Proto"))
	ok := func(fn func([]string) error, args ...string) string {
		t.Helper()
		out, stderr, err := s.run(fn, args...)
		if err != nil {
			t.Errorf("%v: %v\n%s", args, err, stderr)
		}
		return strings.TrimSpace(out)
	}
	// Nothing stored yet.
	if _, _, err := s.run(runStorage, "get", "app.draft"); err == nil || !strings.Contains(err.Error(), `no localStorage "app.draft" (it is empty)`) {
		t.Errorf("storage get of nothing = %v", err)
	}

	if _, _, err := s.run(runClick, "Save"); err != nil {
		t.Fatal(err)
	}
	if got := ok(runStorage, "get", "app.draft"); got != "saved text" {
		t.Errorf("storage get app.draft = %q", got)
	}
	if got := ok(runStorage, "get", "prefs.sort.order"); got != "desc" {
		t.Errorf("storage get prefs.sort.order = %q", got)
	}
	if got := ok(runStorage, "get", "--session", "wizard"); got != "2" {
		t.Errorf("storage get --session wizard = %q", got)
	}
	// sessionStorage is its own area: the local key is not in it.
	if _, _, err := s.run(runStorage, "get", "--session", "app.draft"); err == nil {
		t.Error("a localStorage key read from sessionStorage")
	}
	if keys := ok(runStorage, "get"); keys != "app.draft\nprefs" {
		t.Errorf("storage get (keys) = %q", keys)
	}
}

// A storage key named __proto__ is an ordinary key: it is listed and read by `storage
// get` (a plain object collecting the values would drop it into the prototype setter
// and report it missing).
func TestStorageProtoKeyRealPage(t *testing.T) {
	s := newE2ESession(t, staticSite(storageFixture), corpusOf("Save", "Clear", "Proto"))
	if _, _, err := s.run(runClick, "Proto"); err != nil {
		t.Fatal(err)
	}
	out, _, err := s.run(runStorage, "get", "__proto__")
	if err != nil || strings.TrimSpace(out) != "own" {
		t.Errorf("storage get __proto__ = %q, %v; want own", out, err)
	}
	if keys, _, err := s.run(runStorage, "get"); err != nil || !strings.Contains(keys, "__proto__") {
		t.Errorf("storage get (keys) = %q, %v; want __proto__ listed", keys, err)
	}
	// A trailing dot is not the key before it: draft is stored, draft. is not.
	if _, _, err := s.run(runStorage, "get", "draft."); err == nil || !strings.Contains(err.Error(), `no localStorage "draft."`) {
		t.Errorf("storage get draft. = %v, want it reported missing", err)
	}
}
