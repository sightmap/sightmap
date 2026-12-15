// Web storage reads: `storage get KEY` prints what the page's localStorage (or
// sessionStorage) holds, and `expect --storage KEY=VALUE` / `--storage-absent
// KEY` wait for it, so a check on a saved draft, a persisted display option or a
// remembered choice needs no eval. A value that is JSON can be read into with
// KEY.path (`prefs.sort.order`), the way a request body is.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/sightmap/sightmap/go/browser"
	"github.com/sightmap/sightmap/go/sightmap"
)

// storageRead is one read of a page's storage: the values of the keys asked for
// (a missing key is absent from Values) and every key it has, for a failure
// message to say what is there instead.
type storageRead struct {
	Kind   string // "localStorage" or "sessionStorage"
	Values map[string]string
	Keys   []string
}

// readStorage reads the named keys of the page's local or session storage.
func readStorage(ctx context.Context, conn *browser.CDPConn, session bool, keys []string) (*storageRead, error) {
	kind := "localStorage"
	if session {
		kind = "sessionStorage"
	}
	if keys == nil {
		keys = []string{} // a nil slice would marshal as null
	}
	keysJSON, _ := json.Marshal(keys)
	raw, err := browser.EvalJSON(ctx, conn, fmt.Sprintf(`(() => {
  try {
    // No prototype, so a storage key named __proto__ is an own property here
    // (assigning it on a plain object would call the inherited setter instead).
    const s = window[%q], values = Object.create(null);
    for (const k of %s) { const v = s.getItem(k); if (v !== null) values[k] = v; }
    return {values, keys: Object.keys(s)};
  } catch (e) { return {error: String(e)}; }
})()`, kind, keysJSON))
	if err != nil {
		return nil, err
	}
	var res struct {
		Values map[string]string `json:"values"`
		Keys   []string          `json:"keys"`
		Error  string            `json:"error"`
	}
	if err := json.Unmarshal(raw, &res); err != nil {
		return nil, fmt.Errorf("storage: %w", err)
	}
	if res.Error != "" {
		return nil, fmt.Errorf("storage: %s is not readable on this page: %s", kind, res.Error)
	}
	slices.Sort(res.Keys)
	return &storageRead{Kind: kind, Values: res.Values, Keys: res.Keys}, nil
}

// storageRef is one way to read NAME: the storage key, and a JSON path into its
// value ("" for the whole value).
type storageRef struct{ key, path string }

// storageRefs lists how `a.b.c` can be read, longest key first: the key
// `a.b.c`, then key `a.b` with path `c`, then key `a` with path `b.c`. Keys
// often hold dots (`app.draft`), so the first one that exists and resolves wins,
// and an exact key always beats a path into a shorter one. A split that leaves
// an empty path segment is not a path into anything: `draft.` is the key
// `draft.` and nothing else, never key `draft` with an empty path, which would
// read the whole of a key that was not asked for.
func storageRefs(name string) []storageRef {
	parts := strings.Split(name, ".")
	var out []storageRef
	for i := len(parts); i >= 1; i-- {
		key, path := strings.Join(parts[:i], "."), strings.Join(parts[i:], ".")
		if i < len(parts) && (key == "" || slices.Contains(parts[i:], "")) {
			continue // `a.` and `a..b` leave an empty path segment; `.a` an empty key
		}
		out = append(out, storageRef{key: key, path: path})
	}
	return out
}

// storageKeys is every key the refs of the given names can address.
func storageKeys(names ...string) []string {
	seen := map[string]bool{}
	var out []string
	for _, n := range names {
		for _, r := range storageRefs(n) {
			if !seen[r.key] {
				seen[r.key] = true
				out = append(out, r.key)
			}
		}
	}
	return out
}

// resolve reads name from a storage read: the value, and which key (and path) it
// came from. ok is false when no way of reading name finds a value.
func (r *storageRead) resolve(name string) (val string, ref storageRef, ok bool) {
	for _, ref := range storageRefs(name) {
		raw, has := r.Values[ref.key]
		if !has {
			continue
		}
		if ref.path == "" {
			return raw, ref, true
		}
		if v, found := sightmap.JSONPath(raw, ref.path); found {
			return v, ref, true
		}
	}
	return "", storageRef{}, false
}

// describe says what the storage holds for name, for a failed expectation.
func (r *storageRead) describe(name string) string {
	if v, ref, ok := r.resolve(name); ok {
		at := r.Kind + " " + ref.key
		if ref.path != "" {
			at += " ." + ref.path
		}
		return at + " = " + quoteClip(v, 80)
	}
	// A key that exists but whose JSON path does not: say so.
	for _, ref := range storageRefs(name) {
		if raw, has := r.Values[ref.key]; has && ref.path != "" {
			return fmt.Sprintf("%s %s = %s, with no .%s", r.Kind, ref.key, quoteClip(raw, 60), ref.path)
		}
	}
	return fmt.Sprintf("no %s %q%s", r.Kind, name, keyList(r.Keys))
}

func quoteClip(s string, n int) string { return fmt.Sprintf("%q", clip(s, n)) }

func keyList(keys []string) string {
	if len(keys) == 0 {
		return " (it is empty)"
	}
	if len(keys) > 8 {
		return " (keys: " + strings.Join(keys[:8], ", ") + fmt.Sprintf(", ... %d in all)", len(keys))
	}
	return " (keys: " + strings.Join(keys, ", ") + ")"
}

// storageCondition parses `--storage NAME=VALUE` (or NAME alone, for "has a
// value") into a condition on the page's storage.
func storageCondition(spec string) (condition, string, error) {
	name, want, hasWant := strings.Cut(spec, "=")
	if name == "" {
		return condition{}, "", fmt.Errorf("expect: --storage wants KEY=VALUE (or KEY for present), got %q", spec)
	}
	desc := "storage " + name
	if hasWant {
		desc += "=" + fmt.Sprintf("%q", want)
	} else {
		desc += " present"
	}
	return condition{
		desc: desc,
		ok: func(st *pageState) bool {
			if st.Storage == nil {
				return false
			}
			v, _, ok := st.Storage.resolve(name)
			return ok && (!hasWant || v == want)
		},
		observed: func(st *pageState) string { return storageObserved(st, name) },
	}, name, nil
}

// storageAbsentCondition is `--storage-absent NAME`: nothing is stored under the
// key, or the JSON path into it does not exist.
func storageAbsentCondition(name string) (condition, error) {
	if name == "" {
		return condition{}, errors.New("expect: --storage-absent wants a KEY")
	}
	return condition{
		desc: "storage " + name + " absent",
		ok: func(st *pageState) bool {
			if st.Storage == nil {
				return false
			}
			_, _, ok := st.Storage.resolve(name)
			return !ok
		},
		observed: func(st *pageState) string { return storageObserved(st, name) },
	}, nil
}

func storageObserved(st *pageState, name string) string {
	if st.Storage == nil {
		return "storage not read"
	}
	return st.Storage.describe(name)
}

// runStorage is `storage get [KEY] [--session] [--as VAR]`.
func runStorage(args []string) error {
	usage := "usage: browser storage get [KEY[.json.path]] [--session] [--as VAR]\n" +
		"  prints the localStorage (or --session: sessionStorage) value, one JSON value or string; with no KEY, lists the keys\n" +
		"  KEY.path reads into a JSON value; an exact key containing dots wins over a path into a shorter key\n" +
		"  examples: storage get app.draft   storage get prefs.sort.order   storage get --session wizard.step   storage get"
	if len(args) == 0 || args[0] != "get" {
		return errors.New(usage)
	}
	fs := flag.NewFlagSet("storage get", flag.ContinueOnError)
	addrFlag := fs.String("addr", "", "CDP address (default: the session for --sightmap-dir)")
	tabFlag := fs.String("tab", "", "Target tab ID (from 'browser start' output)")
	sightmapDirFlag := fs.String("sightmap-dir", ".sightmap", "Path to .sightmap/ dir")
	session := fs.Bool("session", false, "Read sessionStorage instead of localStorage")
	asFlag := fs.String("as", "", "In a `run` script: keep the value as $NAME for later steps")
	rest, err := parseFlagsAroundArgs(fs, args[1:])
	if err != nil {
		return err
	}
	if len(rest) > 1 {
		return errors.New(usage)
	}
	if *asFlag != "" && (len(rest) != 1 || !validVarName(*asFlag)) {
		return errors.New("storage get: --as takes a variable name and one KEY")
	}
	conn, err := browser.Connect(resolveCDPAddr(*addrFlag, *sightmapDirFlag), *tabFlag)
	if err != nil {
		return err
	}
	defer conn.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	var keys []string
	if len(rest) == 1 {
		keys = storageKeys(rest[0])
	}
	r, err := readStorage(ctx, conn, *session, keys)
	if err != nil {
		return err
	}
	if len(rest) == 0 {
		for _, k := range r.Keys {
			fmt.Println(k)
		}
		return nil
	}
	v, _, ok := r.resolve(rest[0])
	if !ok {
		return fmt.Errorf("storage get: %s", r.describe(rest[0]))
	}
	if *asFlag != "" {
		setRunVar(*asFlag, v)
		fmt.Printf("%s=%s\n", *asFlag, v)
		return nil
	}
	fmt.Println(v)
	return nil
}
