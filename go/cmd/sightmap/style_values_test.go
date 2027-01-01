package main

import (
	"slices"
	"strings"
	"testing"
)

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
	got := styleNamesIn([]string{"style:color", "style:fontWeight", "text", "style:color", "style:opacity"})
	if want := []string{"color", "font-weight", "opacity"}; !slices.Equal(got, want) {
		t.Errorf("styleNamesIn = %v, want %v", got, want)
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
	out, _, err := s.run(runGet, "Danger", "--props", "style:color,style:font-weight,text")
	if err != nil || strings.TrimSpace(out) != `{"style:color":"rgb(255, 0, 0)","style:font-weight":"400","text":"d"}` {
		t.Errorf("get --props = %q, %v", out, err)
	}
	// A custom property, and the rows of one component told apart by their style.
	out, _, err = s.run(runGet, "Acc", "--props", "style:--accent")
	if err != nil || strings.TrimSpace(out) != `{"style:--accent":"#0a0"}` {
		t.Errorf("get --props custom property = %q, %v", out, err)
	}
	out, _, err = s.run(runGet, "Row", "--props", "style:color")
	if err != nil || strings.TrimSpace(out) != "{\"style:color\":\"rgb(136, 136, 136)\"}\n{\"style:color\":\"rgb(255, 0, 0)\"}" {
		t.Errorf("get Row --props = %q, %v", out, err)
	}
}
