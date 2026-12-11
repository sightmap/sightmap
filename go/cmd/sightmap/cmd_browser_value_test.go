package main

import (
	"strings"
	"testing"

	"github.com/sightmap/sightmap/go/sightmap"
)

func ctrl(tag string, attrs map[string]string, role, value string, kids ...*sightmap.ComponentNode) *sightmap.ComponentNode {
	return &sightmap.ComponentNode{Role: role, Value: value, Element: &sightmap.Element{Tag: tag, Attrs: attrs}, Children: kids}
}

func TestValueControl(t *testing.T) {
	input := ctrl("input", map[string]string{"type": "text"}, "textbox", "")
	cases := []struct {
		name string
		n    *sightmap.ComponentNode
		want *sightmap.ComponentNode // nil: none
	}{
		{"empty text input still has a value", input, input},
		{"textarea", ctrl("textarea", nil, "", ""), nil}, // want set below
		{"checkbox has none", ctrl("input", map[string]string{"type": "checkbox"}, "checkbox", ""), nil},
		{"button has none", ctrl("button", nil, "button", ""), nil},
		{"plain div has none", ctrl("div", nil, "generic", ""), nil},
	}
	cases[1].want = cases[1].n
	for _, c := range cases {
		if got := valueControl(c.n); got != c.want {
			t.Errorf("%s: valueControl = %v, want %v", c.name, got, c.want)
		}
	}
	// contenteditable, by attribute and by role
	for _, n := range []*sightmap.ComponentNode{
		ctrl("div", map[string]string{"contenteditable": ""}, "generic", "x"),
		ctrl("div", map[string]string{"contenteditable": "plaintext-only"}, "generic", ""),
		ctrl("div", nil, "textbox", "x"),
	} {
		if valueControl(n) != n {
			t.Errorf("%v: not read as a value control", n.Element.Attrs)
		}
	}
	if valueControl(ctrl("div", map[string]string{"contenteditable": "false"}, "generic", "")) != nil {
		t.Error("contenteditable=false read as a value control")
	}
	// A wrapper reads its first descendant control; a frame's own document is skipped.
	first := ctrl("input", map[string]string{"type": "text"}, "textbox", "a")
	second := ctrl("input", map[string]string{"type": "text"}, "textbox", "b")
	wrap := ctrl("label", nil, "generic", "", ctrl("span", nil, "generic", ""), first, second)
	if valueControl(wrap) != first {
		t.Error("wrapper did not read its first control")
	}
	frame := ctrl("div", nil, "document", "", second)
	frame.FrameURL = "http://x/frame"
	if valueControl(ctrl("iframe", nil, "Iframe", "", frame)) != nil {
		t.Error("value read through a frame boundary")
	}
}

func TestValueField(t *testing.T) {
	has := componentState{Value: "", HasValue: true}
	if v, ok := field(has, "value"); !ok || v != "" {
		t.Errorf("cleared control: field = %q, %v; want \"\", true", v, ok)
	}
	if _, ok := field(componentState{}, "value"); ok {
		t.Error("component with no control has a value")
	}
	// The corpus wins, as for focused.
	own := componentState{Props: map[string]string{"value": "from-corpus"}, Value: "live", HasValue: true}
	if v, _ := field(own, "value"); v != "from-corpus" {
		t.Errorf("declared value property lost to the built-in: %q", v)
	}
	// get prints value by default when there is one, and says null when asked for it and absent.
	if out := project(componentState{Component: "F", Value: "hi", HasValue: true}, nil); out["value"] != "hi" {
		t.Errorf("project value = %v", out["value"])
	}
	if _, ok := project(has, nil)["value"]; ok {
		t.Error("project printed an empty value")
	}
	if out := project(componentState{}, []string{"value"}); out["value"] != nil {
		t.Errorf("project of no-control value = %v, want nil", out["value"])
	}
	// expect: value=VALUE compares like any property.
	st := &pageState{Nodes: []componentState{{Value: "typed", HasValue: true}}}
	c, err := propCondition("F", "value=typed")
	if err != nil || !c.ok(st) {
		t.Errorf("value=typed: %v %v", err, c.observed(st))
	}
	c, _ = propCondition("F", "value=other")
	if c.ok(st) || !strings.Contains(c.observed(st), `"typed"`) {
		t.Errorf("value=other should fail and say what it saw: %s", c.observed(st))
	}
}

const valueFixture = `<!doctype html><title>t</title><body>
<input data-component="NameField" type="text" value="initial">
<textarea data-component="BioField">hello</textarea>
<select data-component="RoleField"><option value="a">Alpha</option><option value="b" selected>Beta</option></select>
<div data-component="NoteField" contenteditable>note text</div>
<label data-component="WrapField"><input type="text" value="inside"></label>
<button data-component="Save">Save</button>
</body>`

func TestValueRealPage(t *testing.T) {
	s := newE2ESession(t, staticSite(valueFixture), corpusOf("NameField", "BioField", "RoleField", "NoteField", "WrapField", "Save"))
	get := func(q string) string {
		t.Helper()
		out, _, err := s.run(runGet, q, "--props", "value")
		if err != nil {
			t.Fatalf("get %s: %v", q, err)
		}
		return strings.TrimSpace(out)
	}
	for q, want := range map[string]string{
		"NameField": `{"value":"initial"}`, "BioField": `{"value":"hello"}`,
		"RoleField": `{"value":"Beta"}`, "NoteField": `{"value":"note text"}`,
		"WrapField": `{"value":"inside"}`, "Save": `{"value":null}`,
	} {
		if got := get(q); got != want {
			t.Errorf("get %s = %s, want %s", q, got, want)
		}
	}

	// A user's edit shows, not the markup's initial value.
	if _, _, err := s.run(runFill, "NameField", "typed now"); err != nil {
		t.Fatal(err)
	}
	if got := get("NameField"); got != `{"value":"typed now"}` {
		t.Errorf("after fill: %s", got)
	}
	if _, _, err := s.run(runExpect, "NameField", "--prop", "value=typed now"); err != nil {
		t.Errorf("expect value: %v", err)
	}
	// The change lands later: expect waits for it.
	s.eval(`setTimeout(() => { document.querySelector('textarea').value = '' }, 300); 1`)
	// `value=` is the "field is empty" check: it holds once the textarea is cleared.
	if _, _, err := s.run(runExpect, "BioField", "--prop", "value=", "--timeout-ms", "3000"); err != nil {
		t.Errorf("expect value= after clearing: %v", err)
	}
	if _, _, err := s.run(runExpect, "BioField", "--prop", "value!=hello", "--timeout-ms", "3000"); err != nil {
		t.Errorf("expect value!=hello after clearing: %v", err)
	}
	_, _, err := s.run(runExpect, "NameField", "--prop", "value=wrong", "--timeout-ms", "500")
	if err == nil || !strings.Contains(err.Error(), `want NameField value="wrong"; saw value "typed now"`) {
		t.Errorf("failure message = %v", err)
	}
}

// A control under a masked or blocked component keeps its value to itself: that
// is the content SEP-0009 withholds, and `get` must not bring it back.
func TestValueWithheldByPrivacy(t *testing.T) {
	page := `<!doctype html><title>t</title><body>
<div data-component="Masked"><input type="text" value="s3cret"></div>
<input data-component="Blocked" type="text" value="hidden">
<input data-component="Open" type="text" value="shown">
</body>`
	corpus := `version: 1
views:
  - name: Home
    route: /
    components:
      - {name: Masked, selector: '[data-component="Masked"]', privacy: mask}
      - {name: Blocked, selector: '[data-component="Blocked"]', privacy: block}
      - {name: Open, selector: '[data-component="Open"]'}
`
	s := newE2ESession(t, staticSite(page), corpus)
	for q, want := range map[string]string{"Masked": `{"value":null}`, "Blocked": `{"value":null}`, "Open": `{"value":"shown"}`} {
		out, _, err := s.run(runGet, q, "--props", "value")
		if err != nil || strings.TrimSpace(out) != want {
			t.Errorf("get %s = %q, %v; want %s", q, strings.TrimSpace(out), err, want)
		}
	}
}
