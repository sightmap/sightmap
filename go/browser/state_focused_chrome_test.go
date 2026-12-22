package browser

// Real-Chrome test of the `focused` interactive state (SEP-0028): which nodes
// carry it, and when it reads "true".
// Opt-in: SIGHTMAP_CHROME_E2E=1 (uses FindChrome, or SIGHTMAP_CHROME).

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

const focusFixtureTop = `<!doctype html><html><body id="page">
<button id="btn">Go</button>
<button id="dis" disabled>Off</button>
<input id="txt" type="text">
<input id="hid" type="hidden" value="x">
<input id="hidtab" type="hidden" tabindex="0" value="x">
<a id="link" href="#x">link</a>
<a id="nohref">no href</a>
<div id="plain">plain</div>
<div id="tab" tabindex="-1">tab</div>
<div id="edit" contenteditable="true">edit <b id="edit-child">child</b> <div id="edit-nested" contenteditable="true">nested</div></div>
<div id="noedit" contenteditable="false">not editable</div>
<details><summary id="sum">more</summary>body</details>
<div id="host"></div>
<svg width="60" height="20"><a id="svglink" xlink:href="#x"><text y="10">s</text></a><a id="svgnone"><text y="18">n</text></a></svg>
<iframe id="frame" src="/frame" width="300" height="80"></iframe>
<script>
const root = document.getElementById('host').attachShadow({mode: 'open'});
root.innerHTML = '<button id="inner">in shadow</button>';
</script>
</body></html>`

const focusFixtureFrame = `<!doctype html><html><body>
<input id="fin" type="text"><button id="fbtn">F</button>
</body></html>`

func TestFocusedState_Chrome(t *testing.T) {
	ctx, conn := fullPageChrome(t)
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, focusFixtureTop)
	})
	mux.HandleFunc("/frame", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, focusFixtureFrame)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	if err := NavigateAndWaitIdle(ctx, conn, srv.URL+"/", 5*time.Second); err != nil {
		t.Fatal(err)
	}
	for len(ChildFrames(ctx, conn)) != 1 {
		if ctx.Err() != nil {
			t.Fatal("the frame never loaded")
		}
		time.Sleep(100 * time.Millisecond)
	}

	// focused returns the carried value of `focused` for the element with each
	// id ("" when the node does not carry it).
	focused := func(ids ...string) map[string]string {
		t.Helper()
		root, _ := extractFixture(t, ctx, conn)
		out := map[string]string{}
		for _, id := range ids {
			out[id] = byDOMID(root, id).State["focused"]
		}
		return out
	}
	check := func(label string, got, want map[string]string) {
		t.Helper()
		for id, w := range want {
			if got[id] != w {
				t.Errorf("%s: %s focused = %q, want %q", label, id, got[id], w)
			}
		}
	}
	all := []string{"btn", "dis", "txt", "hid", "link", "nohref", "plain", "tab", "edit", "edit-child", "noedit", "sum", "frame", "inner", "fin", "fbtn",
		"host", "page", "hidtab", "edit-nested", "svglink", "svgnone"}

	// Nothing focused: every focusable node carries "false", the rest carry nothing.
	check("nothing focused", focused(all...), map[string]string{
		"btn": "false", "dis": "false", "txt": "false", "link": "false", "tab": "false",
		"edit": "false", "sum": "false", "frame": "false", "inner": "false", "fin": "false", "fbtn": "false",
		"hid": "", "nohref": "", "plain": "", "edit-child": "", "noedit": "",
		// A shadow host that holds no focus, and the body that is only the
		// document's fallback active element, carry nothing; an input of
		// type=hidden carries nothing even with a tabindex; a contenteditable
		// inside an editing host is not a host; an SVG link is focusable with
		// xlink:href alone, like an HTML one with href, and not without.
		"host": "", "page": "", "hidtab": "", "edit-nested": "", "svglink": "false", "svgnone": "",
	})

	focus := func(expr string) {
		t.Helper()
		if _, err := EvalJSON(ctx, conn, expr); err != nil {
			t.Fatal(err)
		}
	}
	focus(`document.getElementById('txt').focus()`)
	check("txt focused", focused(all...), map[string]string{"txt": "true", "btn": "false", "frame": "false", "edit": "false"})

	focus(`document.getElementById('tab').focus()`) // tabindex=-1: focusable by script
	check("tab focused", focused(all...), map[string]string{"tab": "true", "txt": "false"})

	focus(`document.getElementById('edit').focus()`)
	check("contenteditable focused", focused(all...), map[string]string{"edit": "true", "edit-child": "", "tab": "false"})

	focus(`document.getElementById('dis').focus()`) // a disabled control cannot take focus
	check("disabled", focused(all...), map[string]string{"dis": "false", "edit": "true"})

	// An SVG link with xlink:href takes focus, so the probe must carry it.
	focus(`document.getElementById('svglink').focus()`)
	check("svg link focused", focused(all...), map[string]string{"svglink": "true", "edit": "false", "svgnone": ""})

	// Focus inside a shadow root: the host is the document's active element, the
	// button the shadow root's. The host could not take focus itself, but it is
	// the active element, so it carries the state.
	focus(`document.getElementById('host').shadowRoot.getElementById('inner').focus()`)
	check("shadow", focused(all...), map[string]string{"host": "true", "inner": "true", "edit": "false", "svglink": "false"})

	// Focus inside the frame: the input is its own document's active element, and
	// the iframe element is the top document's.
	for _, f := range ChildFrames(ctx, conn) {
		if _, err := f.EvalJSON(ctx, `document.getElementById('fin').focus()`); err != nil {
			t.Fatal(err)
		}
	}
	check("frame", focused(all...), map[string]string{"fin": "true", "fbtn": "false", "frame": "true", "inner": "false", "host": ""})

	// Back to nothing: focus leaves the frame and the page.
	focus(`document.getElementById('frame').blur(); document.activeElement && document.activeElement.blur()`)
	for _, f := range ChildFrames(ctx, conn) {
		if _, err := f.EvalJSON(ctx, `document.activeElement.blur()`); err != nil {
			t.Fatal(err)
		}
	}
	check("blurred", focused(all...), map[string]string{"fin": "false", "frame": "false", "txt": "false", "btn": "false"})
}
