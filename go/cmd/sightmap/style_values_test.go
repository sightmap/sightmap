package main

import (
	"slices"
	"strings"
	"testing"
)

func TestParseColor(t *testing.T) {
	cases := map[string]string{
		"red":                       "rgb(255, 0, 0)",
		"RED":                       "rgb(255, 0, 0)",
		"rebeccapurple":             "rgb(102, 51, 153)",
		"#f00":                      "rgb(255, 0, 0)",
		"#FF0000":                   "rgb(255, 0, 0)",
		"#ff000080":                 "rgba(255, 0, 0, 0.502)",
		"#f008":                     "rgba(255, 0, 0, 0.533)",
		"rgb(255, 0, 0)":            "rgb(255, 0, 0)",
		"rgb(255 0 0)":              "rgb(255, 0, 0)",
		"rgb(100% 0% 0%)":           "rgb(255, 0, 0)",
		"rgba(255, 0, 0, 1)":        "rgb(255, 0, 0)",
		"rgba(255, 0, 0, 0.5)":      "rgba(255, 0, 0, 0.502)",
		"rgb(255 0 0 / 50%)":        "rgba(255, 0, 0, 0.502)",
		"hsl(0, 100%, 50%)":         "rgb(255, 0, 0)",
		"hsl(120deg 100% 25%)":      "rgb(0, 128, 0)",
		"hsla(240, 100%, 50%, 0.5)": "rgba(0, 0, 255, 0.502)",
		"transparent":               "rgba(0, 0, 0, 0)",
		"rgba(0, 0, 0, 0)":          "rgba(0, 0, 0, 0)",
		"  #888  ":                  "rgb(136, 136, 136)",
		"gray":                      "rgb(128, 128, 128)",
	}
	for in, want := range cases {
		if got, ok := parseColor(in); !ok || got != want {
			t.Errorf("parseColor(%q) = %q, %v; want %q", in, got, ok, want)
		}
	}
	for _, in := range []string{"", "bold", "12px", "#12", "#ggg", "rgb(1, 2)", "oklch(0.5 0.2 30)", "color(display-p3 1 0 0)", "currentcolor"} {
		if got, ok := parseColor(in); ok {
			t.Errorf("parseColor(%q) = %q, want no colour", in, got)
		}
	}
}

func TestStyleValuesEqual(t *testing.T) {
	cases := []struct {
		prop, a, b string
		eq         bool
	}{
		{"color", "rgb(136, 136, 136)", "#888", true},
		{"color", "rgb(136, 136, 136)", "#888888", true},
		{"color", "rgb(255, 0, 0)", "red", true},
		{"color", "rgb(255, 0, 0)", "blue", false},
		{"background-color", "rgba(0, 0, 0, 0)", "transparent", true},
		{"color", "rgba(255, 0, 0, 0.5)", "rgb(255 0 0 / 0.5)", true},
		{"opacity", "0.5", "0.50", true},
		{"opacity", "0.5", ".5", true},
		{"opacity", "1", "0.5", false},
		{"font-weight", "600", "600", true},
		{"font-weight", "700", "bold", true},
		{"font-weight", "400", "normal", true},
		{"font-weight", "600", "bold", false},
		{"font-style", "italic", "ITALIC", true},
		{"font-style", "italic", "normal", false},
		{"font-size", "16px", "16.0px", true},
		{"font-size", "16px", "16", true},
		{"width", "120px", "120%", false},
		{"font-size", "16px", "1rem", false}, // computed values are px; rem is not converted
		{"text-decoration-line", "line-through", "line-through", true},
		{"font-family", `"Inter",  sans-serif`, `"Inter", sans-serif`, true},
		// Alpha: a browser stores 8 bits, so its serialization of an 8-bit alpha
		// matches the hex, but a nearly opaque colour is not the opaque one.
		{"color", "rgba(255, 0, 0, 0.996)", "#ff0000fe", true},
		{"color", "rgba(255, 0, 0, 0.996)", "red", false},
		{"color", "#ff0000fe", "red", false},
		{"color", "#ff0000fe", "rgb(255, 0, 0)", false},
		{"color", "rgba(255, 0, 0, 0.5)", "#ff000080", true},
		{"color", "rgba(255, 0, 0, 0.5)", "rgba(255, 0, 0, 0.51)", false},
		{"color", "rgba(255, 0, 0, 0.003)", "transparent", false},
		{"background-color", "rgba(0, 0, 0, 0.001)", "transparent", true}, // under half of 1/255
		// Case: folded only for syntax CSS reads case-insensitively.
		{"--status", "Ready", "ready", false},
		{"--status", "Ready", "Ready", true},
		{"--status", " Ready  now ", "Ready now", true},
		{"--accent", "Red", "red", true}, // a named colour is case-insensitive wherever it appears
		{"--status", "Ready", "READY", false},
		{"background-image", `url("/Img/A.png")`, `url("/img/a.png")`, false},
		{"background-image", `url("/Img/A.png")`, `url("/Img/A.png")`, true},
		{"font-style", "Italic", "italic", true},
		{"text-decoration-line", "Underline Solid", "underline solid", true},
		{"font-family", `"Inter", sans-serif`, `"inter", sans-serif`, false},
		{"color", "RED", "Rgb(255 0 0)", true},
		{"color", "#FF0000", "red", true},
		{"font-weight", "BOLD", "700", true},
	}
	for _, c := range cases {
		if got := styleValuesEqual(c.prop, c.a, c.b); got != c.eq {
			t.Errorf("styleValuesEqual(%s, %q, %q) = %v, want %v", c.prop, c.a, c.b, got, c.eq)
		}
	}
}

func TestStyleProp(t *testing.T) {
	cases := map[string]string{"style:color": "color", "style:font-weight": "font-weight", "style:fontWeight": "font-weight", "style:--accent": "--accent", "style:backgroundColor": "background-color"}
	for in, want := range cases {
		if got, ok := styleProp(in); !ok || got != want {
			t.Errorf("styleProp(%q) = %q, %v; want %q", in, got, ok, want)
		}
	}
	for _, in := range []string{"color", "style:", "text", "styles:x"} {
		if _, ok := styleProp(in); ok {
			t.Errorf("styleProp(%q) accepted", in)
		}
	}
	got := styleNamesIn([]string{"style:color=red", "style:fontWeight>=600", "text=a", "style:color!=blue", "style:opacity", "text|style:font-style=a,b"})
	if want := []string{"color", "font-weight", "opacity", "font-style"}; !slices.Equal(got, want) {
		t.Errorf("styleNamesIn = %v, want %v", got, want)
	}
}

func TestStylePropCondition(t *testing.T) {
	st := &pageState{Nodes: []componentState{{Styles: map[string]string{"color": "rgb(255, 0, 0)", "opacity": "0.5", "font-weight": "600", "font-size": "14px"}}}}
	cases := []struct {
		spec string
		ok   bool
	}{
		{"style:color=red", true},
		{"style:color=#f00", true},
		{"style:color=rgb(255 0 0)", true},
		{"style:color=blue", false},
		{"style:color!=blue", true},
		{"style:color!=red", false},
		{"style:opacity=0.5", true},
		{"style:opacity=0.50", true},
		{"style:opacity<1", true},
		{"style:opacity>=0.5", true},
		{"style:opacity=0.5~0.01", true},
		{"style:font-weight=600", true},
		{"style:fontWeight>=600", true},
		{"style:font-weight=bold", false},
		{"style:font-size>=14", true}, // 14px compares as 14
		{"style:font-size<14", false},
		{"style:nope=x", false},
		{"style:color^=rgb", true}, // prefix and substring forms compare the raw value
	}
	for _, c := range cases {
		cond, err := propCondition("P", c.spec)
		if err != nil {
			t.Fatalf("%s: %v", c.spec, err)
		}
		if got := cond.ok(st); got != c.ok {
			t.Errorf("%s: ok = %v, want %v (saw %s)", c.spec, got, c.ok, cond.observed(st))
		}
	}
	cond, _ := propCondition("P", "style:color=blue")
	if obs := cond.observed(st); obs != `style:color "rgb(255, 0, 0)"` {
		t.Errorf("observed = %q", obs)
	}
	// get --props style:color on a component whose style was not read says null.
	if out := project(componentState{}, []string{"style:color"}); out["style:color"] != nil {
		t.Errorf("project = %v", out)
	}
	if v, ok := field(st.Nodes[0], "style:fontWeight"); !ok || v != "600" {
		t.Errorf("field camelCase = %q, %v", v, ok)
	}
}

const styleFixture = `<!doctype html><title>t</title>
<style>
.muted{color:#888} .danger{color:red} .named{color:rebeccapurple} .semi{font-weight:600}
.fade{opacity:.5} .ital{font-style:italic} .big{font-size:20px} .acc{--accent:#0a0; color:var(--accent)}
.hsl{color:hsl(240 100% 50%)}
</style><body>
<p data-component="Muted" class="muted">m</p><p data-component="Danger" class="danger">d</p>
<p data-component="Named" class="named">n</p><p data-component="Semi" class="semi">s</p>
<p data-component="Fade" class="fade">f</p><p data-component="Ital" class="ital">i</p>
<p data-component="Big" class="big">b</p><p data-component="Acc" class="acc">a</p>
<p data-component="Hsl" class="hsl">h</p>
<p data-component="Row" class="muted">one</p><p data-component="Row" class="danger">two</p>
</body>`

func TestComputedStyleRealPage(t *testing.T) {
	s := newE2ESession(t, staticSite(styleFixture), corpusOf("Muted", "Danger", "Named", "Semi", "Fade", "Ital", "Big", "Acc", "Hsl", "Row"))
	expectOK := func(args ...string) {
		t.Helper()
		if _, _, err := s.run(runExpect, append(args, "--timeout-ms", "300")...); err != nil {
			t.Errorf("expect %v: %v", args, err)
		}
	}
	// Colours hold however they are written.
	expectOK("Muted", "--prop", "style:color=#888")
	expectOK("Muted", "--prop", "style:color=rgb(136 136 136)")
	expectOK("Danger", "--prop", "style:color=red")
	expectOK("Named", "--prop", "style:color=rebeccapurple")
	expectOK("Hsl", "--prop", "style:color=blue")
	expectOK("Acc", "--prop", "style:color=#0a0")
	expectOK("Acc", "--prop", "style:--accent=#0a0")
	expectOK("Semi", "--prop", "style:font-weight=600", "--prop", "style:fontWeight>=600")
	expectOK("Fade", "--prop", "style:opacity=0.5")
	expectOK("Ital", "--prop", "style:font-style=italic")
	expectOK("Big", "--prop", "style:font-size=20", "--prop", "style:font-size=20px")
	expectOK("Muted", "--prop", "style:color!=red")
	// A rule that compares rows.
	// (List conditions compare the page's own text, so write the colours as it does.)
	expectOK("Row", "--seq", `style:color=rgb(136\, 136\, 136),rgb(255\, 0\, 0)`)

	out, _, err := s.run(runGet, "Danger", "--props", "style:color,style:font-weight,text")
	if err != nil || strings.TrimSpace(out) != `{"style:color":"rgb(255, 0, 0)","style:font-weight":"400","text":"d"}` {
		t.Errorf("get --props = %q, %v", out, err)
	}
	// A wrong value fails with want/saw in the page's own form.
	_, _, err = s.run(runExpect, "Danger", "--prop", "style:color=#888", "--timeout-ms", "300")
	if err == nil || !strings.Contains(err.Error(), `want Danger style:color="#888"; saw style:color "rgb(255, 0, 0)"`) {
		t.Errorf("failure = %v", err)
	}
	// The wait works on a style that changes after the check starts.
	s.eval(`setTimeout(() => document.querySelector('.fade').style.opacity = '1', 400); 1`)
	if _, _, err := s.run(runExpect, "Fade", "--prop", "style:opacity=1", "--timeout-ms", "3000"); err != nil {
		t.Errorf("waiting for a style change: %v", err)
	}
}
