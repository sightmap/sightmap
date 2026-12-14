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
	textarea := ctrl("textarea", nil, "", "")
	editable := ctrl("div", map[string]string{"contenteditable": ""}, "generic", "x")
	plain := ctrl("div", map[string]string{"contenteditable": "plaintext-only"}, "generic", "")
	editTrue := ctrl("div", map[string]string{"contenteditable": "TRUE"}, "generic", "")
	roleBox := ctrl("div", nil, "textbox", "x")
	password := ctrl("input", map[string]string{"type": "password"}, "textbox", "hunter2")

	// A wrapper reads its first descendant control; a frame's own document is skipped.
	first := ctrl("input", map[string]string{"type": "text"}, "textbox", "a")
	second := ctrl("input", map[string]string{"type": "text"}, "textbox", "b")
	wrap := ctrl("label", nil, "generic", "", ctrl("span", nil, "generic", ""), first, second)
	frame := ctrl("div", nil, "document", "", second)
	frame.FrameURL = "http://x/frame"
	inFrame := ctrl("iframe", nil, "Iframe", "", frame)

	// contenteditable="off" is an invalid token, so it inherits: not an editing
	// host, and the search goes on to the real input inside it.
	inner := ctrl("input", map[string]string{"type": "text"}, "textbox", "real")
	offWrap := ctrl("div", map[string]string{"contenteditable": "off"}, "generic", "", inner)
	falseWrap := ctrl("div", map[string]string{"contenteditable": "false"}, "generic", "", inner)
	offAlone := ctrl("div", map[string]string{"contenteditable": "off"}, "generic", "")

	cases := []struct {
		name string
		n    *sightmap.ComponentNode
		want *sightmap.ComponentNode // nil: none
	}{
		{"empty text input still has a value", input, input},
		{"textarea", textarea, textarea},
		{"checkbox has none", ctrl("input", map[string]string{"type": "checkbox"}, "checkbox", ""), nil},
		{"button has none", ctrl("button", nil, "button", ""), nil},
		{"plain div has none", ctrl("div", nil, "generic", ""), nil},
		{"contenteditable attribute alone", editable, editable},
		{"contenteditable=plaintext-only", plain, plain},
		{"contenteditable=true, any case", editTrue, editTrue},
		{"textbox role", roleBox, roleBox},
		{"contenteditable=false is no host", ctrl("div", map[string]string{"contenteditable": "false"}, "generic", ""), nil},
		{"contenteditable=off is no host", offAlone, nil},
		{"contenteditable=off wrapper reaches its input", offWrap, inner},
		{"contenteditable=false wrapper reaches its input", falseWrap, inner},
		{"wrapper reads its first control", wrap, first},
		{"a frame boundary is not crossed", inFrame, nil},
	}
	for _, c := range cases {
		if got := valueControl(c.n); got != c.want {
			t.Errorf("%s: valueControl = %v, want %v", c.name, got, c.want)
		}
	}
	// A password input is still the control (a wrapper must not fall through to
	// a later one), but readValue never reads it.
	if valueControl(password) != password {
		t.Error("password input is not the control")
	}
}

func TestReadValue(t *testing.T) {
	none := func(*sightmap.ComponentNode) string { return "" }
	with := func(p string) func(*sightmap.ComponentNode) string {
		return func(*sightmap.ComponentNode) string { return p }
	}
	text := func(v string) *sightmap.ComponentNode {
		return ctrl("input", map[string]string{"type": "text"}, "textbox", v)
	}
	password := ctrl("input", map[string]string{"type": "password"}, "textbox", "hunter2")
	// Whatever Chrome reports for a password's AX value, it is never read.
	maskedByChrome := ctrl("input", map[string]string{"type": "PASSWORD"}, "textbox", "\u2022\u2022\u2022")
	wrapPassword := ctrl("label", nil, "generic", "", password, text("next"))

	cases := []struct {
		name    string
		n       *sightmap.ComponentNode
		privacy func(*sightmap.ComponentNode) string
		want    string
		wantOK  bool
	}{
		{"text input", text("hi"), none, "hi", true},
		{"cleared input reads empty", text(""), none, "", true},
		{"unmask", text("hi"), with("unmask"), "hi", true},
		{"mask withholds", text("hi"), with("mask"), "", false},
		{"block withholds", text("hi"), with("block"), "", false},
		{"password reads nothing", password, none, "", false},
		{"password reads nothing, any case", maskedByChrome, none, "", false},
		{"wrapper of a password reads nothing, not the next control", wrapPassword, none, "", false},
		{"no control", ctrl("div", nil, "generic", ""), none, "", false},
	}
	for _, c := range cases {
		got, ok := readValue(c.n, c.privacy)
		if got != c.want || ok != c.wantOK {
			t.Errorf("%s: readValue = %q, %v; want %q, %v", c.name, got, ok, c.want, c.wantOK)
		}
	}
}

func TestValueField(t *testing.T) {
	cleared := componentState{Value: "", HasValue: true}
	live := componentState{Value: "live", HasValue: true}
	cases := []struct {
		name   string
		n      componentState
		want   string
		wantOK bool
	}{
		{"cleared control reads empty", cleared, "", true},
		{"no control reads nothing", componentState{}, "", false},
		{"the corpus wins over the built-in", componentState{Props: map[string]string{"value": "from-corpus"}, Value: "live", HasValue: true}, "from-corpus", true},
		{"a declared value that resolved to nothing is not the built-in", componentState{DeclaresValue: true, Value: "live", HasValue: true}, "", false},
		{"a declared value, withheld or absent, with no control", componentState{DeclaresValue: true}, "", false},
		{"a declared value that resolved still wins", componentState{DeclaresValue: true, Props: map[string]string{"value": "p"}, Value: "live", HasValue: true}, "p", true},
		{"a declared other name leaves value to the built-in", live, "live", true},
	}
	for _, c := range cases {
		if v, ok := field(c.n, "value"); v != c.want || ok != c.wantOK {
			t.Errorf("%s: field = %q, %v; want %q, %v", c.name, v, ok, c.want, c.wantOK)
		}
	}
}

func TestValueProject(t *testing.T) {
	cases := []struct {
		name   string
		n      componentState
		fields []string
		want   any // nil: the key is null (with fields) or absent (without)
	}{
		{"printed by default when there is one", componentState{Component: "F", Value: "hi", HasValue: true}, nil, "hi"},
		{"an empty value is not printed by default", componentState{Value: "", HasValue: true}, nil, nil},
		{"asked for and absent is null", componentState{}, []string{"value"}, nil},
		{"a declared value, absent or withheld, is not filled in by default", componentState{DeclaresValue: true, Value: "live", HasValue: true}, nil, nil},
		{"a declared value, absent or withheld, asked for is null", componentState{DeclaresValue: true, Value: "live", HasValue: true}, []string{"value"}, nil},
		{"a declared value that resolved prints the corpus's", componentState{DeclaresValue: true, Props: map[string]string{"value": "p"}, Value: "live", HasValue: true}, nil, "p"},
	}
	for _, c := range cases {
		if got := project(c.n, c.fields)["value"]; got != c.want {
			t.Errorf("%s: project value = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestValueExpect(t *testing.T) {
	st := &pageState{Nodes: []componentState{{Value: "typed", HasValue: true}}}
	c, err := propCondition("F", "value=typed")
	if err != nil || !c.ok(st) {
		t.Errorf("value=typed: %v %v", err, c.observed(st))
	}
	c, _ = propCondition("F", "value=other")
	if c.ok(st) || !strings.Contains(c.observed(st), `"typed"`) {
		t.Errorf("value=other should fail and say what it saw: %s", c.observed(st))
	}
	// A declared value that resolved to nothing must not let the control's value
	// satisfy the check.
	declared := &pageState{Nodes: []componentState{{DeclaresValue: true, Value: "typed", HasValue: true}}}
	c, _ = propCondition("F", "value=typed")
	if c.ok(declared) {
		t.Error("value=typed passed against the built-in when the corpus declares value")
	}
}

const valueFixture = `<!doctype html><title>t</title><body>
<input data-component="NameField" type="text" value="initial">
<textarea data-component="BioField">hello</textarea>
<select data-component="RoleField"><option value="a">Alpha</option><option value="b" selected>Beta</option></select>
<div data-component="NoteField" contenteditable>note text</div>
<label data-component="WrapField"><input type="text" value="inside"></label>
<input data-component="Secret" type="password" value="hunter2">
<label data-component="WrapSecret"><input type="password" value="hunter3"></label>
<button data-component="Save">Save</button>
</body>`

func TestValueRealPage(t *testing.T) {
	s := newE2ESession(t, staticSite(valueFixture), corpusOf("NameField", "BioField", "RoleField", "NoteField", "WrapField", "Secret", "WrapSecret", "Save"))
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
		// Never a typed password, whatever Chrome reports for its AX value.
		"Secret": `{"value":null}`, "WrapSecret": `{"value":null}`,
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
