package sightmap_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/sightmap/sightmap/go/sightmap"
)

// The spec conformance fixtures under spec/conformance/*.fixture each carry an
// expected.json whose `cases` are executed by almost nothing: the JS runner
// (spec/scripts/validate-sightmap.mjs) only schema-validates the YAML, and the
// Go match runner (go/match/conformance_test.go) reads a different corpus under
// go/conformance/fixtures. So a fixture could assert diagnostics the reference
// validator never produces and still stay green.
//
// runSpecValidateFixtures closes that gap for `validate` cases: it runs the
// reference validator (the same sightmap.Validate the `validate` command calls)
// over each fixture matching glob and asserts its `validate` case's diagnostics
// exactly. It is scoped by glob on purpose: a whole-suite executor also needs the
// match/lint/explain commands, so a full executor is separate work.
func TestSpecConformance_RequestPropertyFixtures(t *testing.T) {
	runSpecValidateFixtures(t, "*-request-properties.fixture")
}

func TestSpecConformance_MessageFixtures(t *testing.T) {
	runSpecValidateFixtures(t, "*-messages.fixture")
}

func TestSpecConformance_MessagePropertyFixtures(t *testing.T) {
	runSpecValidateFixtures(t, "*-message-properties.fixture")
}

func TestSpecConformance_EnvironmentFixtures(t *testing.T) {
	runSpecValidateFixtures(t, "*-environment*.fixture")
}

func TestSpecConformance_TagFixtures(t *testing.T) {
	runSpecValidateFixtures(t, "*-tags.fixture")
	runSpecValidateFixtures(t, "*-message-tags-ambiguity.fixture")
}

func TestSpecConformance_ComponentPrivacyFixtures(t *testing.T) {
	runSpecValidateFixtures(t, "*-component-privacy.fixture")
}

func TestSpecConformance_ComponentWatchFixtures(t *testing.T) {
	runSpecValidateFixtures(t, "*-component-watch.fixture")
}

func TestSpecConformance_ExtractFixtures(t *testing.T) {
	runSpecValidateFixtures(t, "*-extract-*.fixture")
}

func TestSpecConformance_URLPropertyFixtures(t *testing.T) {
	runSpecValidateFixtures(t, "*-url-properties.fixture")
	runSpecValidateFixtures(t, "*-route-binding-conflict.fixture")
}

func TestSpecConformance_ComponentDefinitionFixtures(t *testing.T) {
	runSpecValidateFixtures(t, "*-component-definitions.fixture")
}

func TestSpecConformance_EntityIDFixtures(t *testing.T) {
	runSpecValidateFixtures(t, "*-entity-id*.fixture")
}

func TestSpecConformance_RouteQueryFixtures(t *testing.T) {
	runSpecValidateFixtures(t, "*-route-query-*.fixture")
	runSpecMatchFixtures(t, "*-route-query-*.fixture")
	runSpecMatchFixtures(t, "*-route-precedence.fixture")
	runSpecMatchFixtures(t, "*-route-trailing-slash.fixture")
}

// runSpecMatchFixtures runs each fixture's `match` cases that assert a view
// name or a request list against ViewForURL and RequestsForURL.
func runSpecMatchFixtures(t *testing.T, glob string) {
	t.Helper()
	const root = "../../spec/conformance"
	if _, err := os.Stat(root); err != nil {
		t.Skipf("spec conformance fixtures not reachable from the module (%v)", err)
	}
	fixtures, err := filepath.Glob(filepath.Join(root, glob))
	if err != nil {
		t.Fatal(err)
	}
	if len(fixtures) == 0 {
		t.Fatalf("no fixtures matched %q; did a fixture move or get renamed?", glob)
	}
	for _, dir := range fixtures {
		t.Run(filepath.Base(dir)+"/match", func(t *testing.T) {
			corpus, err := sightmap.Load(filepath.Join(dir, "sightmap"))
			if err != nil {
				t.Fatalf("load corpus: %v", err)
			}
			data, err := os.ReadFile(filepath.Join(dir, "expected.json"))
			if err != nil {
				t.Fatalf("read expected.json: %v", err)
			}
			var doc struct {
				Cases []struct {
					Command string `json:"command"`
					Args    struct {
						URL    string `json:"url"`
						Method string `json:"method"`
					} `json:"args"`
					Expected struct {
						Result struct {
							// A pointer to a RawMessage tells "view": null (a
							// pointer to JSON null) from an absent key (nil).
							View     *json.RawMessage `json:"view"`
							Requests []struct {
								Name string `json:"name"`
							} `json:"requests"`
						} `json:"result"`
					} `json:"expected"`
				} `json:"cases"`
			}
			if err := json.Unmarshal(data, &doc); err != nil {
				t.Fatalf("parse expected.json: %v", err)
			}
			for _, c := range doc.Cases {
				if c.Command != "match" {
					continue
				}
				if raw := c.Expected.Result.View; raw != nil {
					var want struct {
						Name string `json:"name"`
					}
					// null decodes to the zero value: no view expected.
					if err := json.Unmarshal(*raw, &want); err != nil {
						t.Fatalf("match %q: parse expected view: %v", c.Args.URL, err)
					}
					got := ""
					if v := corpus.ViewForURL(c.Args.URL); v != nil {
						got = v.Name
					}
					if got != want.Name {
						t.Errorf("match %q: view %q, want %q", c.Args.URL, got, want.Name)
					}
				}
				if want := c.Expected.Result.Requests; want != nil {
					got := corpus.RequestsForURL(c.Args.URL, c.Args.Method)
					if len(got) < len(want) {
						t.Errorf("match %q: %d requests, want at least %d", c.Args.URL, len(got), len(want))
						continue
					}
					for i := range want {
						if got[i].Name != want[i].Name {
							t.Errorf("match %q: request %d is %q, want %q", c.Args.URL, i, got[i].Name, want[i].Name)
						}
					}
				}
			}
		})
	}
}

// TestSpecConformance_SelectorProfileFixtures covers SEP-0018 selector
// validation: chain-evaluability, the capture-baseline profile, and breadth.
func TestSpecConformance_SelectorProfileFixtures(t *testing.T) {
	runSpecValidateFixtures(t, "032-selector-profile.fixture")
}

func runSpecValidateFixtures(t *testing.T, glob string) {
	t.Helper()
	const root = "../../spec/conformance"
	if _, err := os.Stat(root); err != nil {
		t.Skipf("spec conformance fixtures not reachable from the module (%v)", err)
	}
	fixtures, err := filepath.Glob(filepath.Join(root, glob))
	if err != nil {
		t.Fatal(err)
	}
	if len(fixtures) == 0 {
		t.Fatalf("no fixtures matched %q; did a fixture move or get renamed?", glob)
	}
	for _, dir := range fixtures {
		t.Run(filepath.Base(dir), func(t *testing.T) {
			corpus, err := sightmap.Load(filepath.Join(dir, "sightmap"))
			if err != nil {
				t.Fatalf("load corpus: %v", err)
			}
			got := validateDiagnostics(corpus)
			want := expectedValidateDiagnostics(t, filepath.Join(dir, "expected.json"))

			sortDiags(got)
			sortDiags(want)
			if len(got) != len(want) {
				t.Fatalf("validate diagnostics do not match expected.json\n got: %v\nwant: %v", got, want)
			}
			for i := range got {
				if got[i] != want[i] {
					t.Fatalf("validate diagnostics do not match expected.json\n got: %v\nwant: %v", got, want)
				}
			}
		})
	}
}

type specDiag struct {
	Code     string `json:"code"`
	Severity string `json:"severity"`
}

// validateDiagnostics runs the checks the `validate` command runs and returns
// each finding as a {code, severity} pair. Validate() is the whole story for a
// property/message corpus (the command's extra "no-views" nudge only fires for
// a corpus with global components).
func validateDiagnostics(c *sightmap.Corpus) []specDiag {
	var out []specDiag
	for _, f := range sightmap.Validate(c) {
		sev := "warning"
		if f.IsError() {
			sev = "error"
		}
		out = append(out, specDiag{Code: f.Code, Severity: sev})
	}
	return out
}

func expectedValidateDiagnostics(t *testing.T, path string) []specDiag {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read expected.json: %v", err)
	}
	var doc struct {
		Cases []struct {
			Command  string `json:"command"`
			Expected struct {
				Diagnostics []specDiag `json:"diagnostics"`
			} `json:"expected"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("parse expected.json: %v", err)
	}
	for _, c := range doc.Cases {
		if c.Command == "validate" {
			return c.Expected.Diagnostics
		}
	}
	t.Fatalf("expected.json has no validate case")
	return nil
}

func sortDiags(d []specDiag) {
	sort.Slice(d, func(i, j int) bool {
		if d[i].Code != d[j].Code {
			return d[i].Code < d[j].Code
		}
		return d[i].Severity < d[j].Severity
	})
}

func TestSpecConformance_RouteMatchFixtures(t *testing.T) {
	runSpecMatchViewFixtures(t, "*-route-trailing-slash.fixture")
	runSpecMatchViewFixtures(t, "*-route-page-name.fixture")
}

// runSpecMatchViewFixtures executes the `match` cases of each fixture matching
// glob, asserting only the selected view's name (or its absence), which is all
// a route-matching fixture states.
func runSpecMatchViewFixtures(t *testing.T, glob string) {
	t.Helper()
	const root = "../../spec/conformance"
	if _, err := os.Stat(root); err != nil {
		t.Skipf("spec conformance fixtures not reachable from the module (%v)", err)
	}
	fixtures, err := filepath.Glob(filepath.Join(root, glob))
	if err != nil {
		t.Fatal(err)
	}
	if len(fixtures) == 0 {
		t.Fatalf("no fixtures matched %q; did a fixture move or get renamed?", glob)
	}
	for _, dir := range fixtures {
		t.Run(filepath.Base(dir), func(t *testing.T) {
			corpus, err := sightmap.Load(filepath.Join(dir, "sightmap"))
			if err != nil {
				t.Fatalf("load corpus: %v", err)
			}
			data, err := os.ReadFile(filepath.Join(dir, "expected.json"))
			if err != nil {
				t.Fatalf("read expected.json: %v", err)
			}
			var doc struct {
				Cases []struct {
					Command string `json:"command"`
					Args    struct {
						URL string `json:"url"`
					} `json:"args"`
					Expected struct {
						Result struct {
							View *struct {
								Name string `json:"name"`
							} `json:"view"`
						} `json:"result"`
					} `json:"expected"`
				} `json:"cases"`
			}
			if err := json.Unmarshal(data, &doc); err != nil {
				t.Fatalf("parse expected.json: %v", err)
			}
			n := 0
			for _, c := range doc.Cases {
				if c.Command != "match" {
					continue
				}
				n++
				want := ""
				if c.Expected.Result.View != nil {
					want = c.Expected.Result.View.Name
				}
				got := ""
				if v := corpus.ViewForURL(c.Args.URL); v != nil {
					got = v.Name
				}
				if got != want {
					t.Errorf("match %q: view = %q, want %q", c.Args.URL, got, want)
				}
			}
			if n == 0 {
				t.Fatal("fixture has no match cases")
			}
		})
	}
}
