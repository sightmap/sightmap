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

func TestStorageConditions(t *testing.T) {
	st := &pageState{Storage: &storageRead{Kind: "localStorage", Values: map[string]string{"draft": "hi", "prefs": `{"sort":"desc"}`}}}
	cases := []struct {
		spec string
		ok   bool
	}{
		{"draft=hi", true}, {"draft=bye", false}, {"draft", true}, {"nope", false},
		{"prefs.sort=desc", true}, {"prefs.sort=asc", false}, {"prefs.sort", true}, {"prefs.other", false},
		{"draft=", false}, // present and non-empty is not equal to ""
	}
	for _, c := range cases {
		cond, _, err := storageCondition(c.spec)
		if err != nil {
			t.Fatal(err)
		}
		if got := cond.ok(st); got != c.ok {
			t.Errorf("--storage %s: ok = %v, want %v (saw %s)", c.spec, got, c.ok, cond.observed(st))
		}
	}
	for name, want := range map[string]bool{"nope": true, "draft": false, "prefs.sort": false, "prefs.other": true} {
		cond, _ := storageAbsentCondition(name)
		if got := cond.ok(st); got != want {
			t.Errorf("--storage-absent %s: ok = %v, want %v", name, got, want)
		}
	}
	// Before the read, nothing holds, absence included.
	if c, _ := storageAbsentCondition("x"); c.ok(&pageState{}) {
		t.Error("absent held with no read")
	}
	if _, _, err := storageCondition("=x"); err == nil {
		t.Error("empty key accepted")
	}
	cond, _, _ := storageCondition("draft=bye")
	if !strings.Contains(cond.desc, `storage draft="bye"`) || cond.observed(st) != `localStorage draft = "hi"` {
		t.Errorf("desc %q, observed %q", cond.desc, cond.observed(st))
	}
}

const storageFixture = `<!doctype html><title>t</title><body>
<button data-component="Save" onclick="localStorage.setItem('app.draft', 'saved text');
  localStorage.setItem('prefs', JSON.stringify({sort: {order: 'desc'}, cols: ['a', 'b']}));
  sessionStorage.setItem('wizard', '2')">save</button>
<button data-component="Clear" onclick="localStorage.removeItem('app.draft')">clear</button>
</body>`

func TestStorageRealPage(t *testing.T) {
	s := newE2ESession(t, staticSite(storageFixture), corpusOf("Save", "Clear"))
	ok := func(fn func([]string) error, args ...string) string {
		t.Helper()
		out, stderr, err := s.run(fn, args...)
		if err != nil {
			t.Errorf("%v: %v\n%s", args, err, stderr)
		}
		return strings.TrimSpace(out)
	}
	// Nothing stored yet.
	ok(runExpect, "--storage-absent", "app.draft", "--timeout-ms", "300")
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

	ok(runExpect, "--storage", "app.draft=saved text", "--storage", "prefs.sort.order=desc", "--storage", "prefs.cols.1=b", "--timeout-ms", "300")
	ok(runExpect, "--session", "--storage", "wizard=2", "--timeout-ms", "300")
	// A wrong value says what is there.
	_, _, err := s.run(runExpect, "--storage", "app.draft=other", "--timeout-ms", "300")
	if err == nil || !strings.Contains(err.Error(), `want storage app.draft="other"; saw localStorage app.draft = "saved text"`) {
		t.Errorf("failure = %v", err)
	}
	// Absence is waited for: the page removes the key after the check starts.
	s.eval(`setTimeout(() => localStorage.removeItem('app.draft'), 400); 1`)
	ok(runExpect, "--storage-absent", "app.draft", "--timeout-ms", "3000")
	_, _, err = s.run(runExpect, "--storage-absent", "prefs.sort.order", "--timeout-ms", "300")
	if err == nil || !strings.Contains(err.Error(), `localStorage prefs .sort.order = "desc"`) {
		t.Errorf("absent failure = %v", err)
	}

	// As run steps, with the value kept for later.
	f := t.TempDir() + "/j.steps"
	script := "storage get prefs.cols.0 --as FIRST\nexpect --storage prefs.cols.0=$FIRST\nclick Clear\nexpect --storage-absent app.draft\n"
	if err := writeFile(f, script); err != nil {
		t.Fatal(err)
	}
	if _, stderr, err := s.run(runRun, f); err != nil {
		t.Fatalf("run: %v\n%s", err, stderr)
	}
}

func TestStorageIsARunStep(t *testing.T) {
	if runSteps["storage"] == nil {
		t.Error("storage is not a run step")
	}
	if actionSteps["storage"] {
		t.Error("storage reads; it must not start a --since step window")
	}
}
