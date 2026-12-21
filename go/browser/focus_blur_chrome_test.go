package browser

// Real-Chrome test of the Focus, Blur and BlurActive actions.
// Opt-in: SIGHTMAP_CHROME_E2E=1 (uses FindChrome, or SIGHTMAP_CHROME).

import (
	"fmt"
	"testing"

	"github.com/sightmap/sightmap/go/sightmap"
)

// TestFocusAndBlurActions_Chrome: Focus makes the element its document's active
// element in whichever frame holds it, Blur takes it off only when it is the
// focused one, and BlurActive blurs whatever the top document has focused.
func TestFocusAndBlurActions_Chrome(t *testing.T) {
	ctx, conn, _, _ := loadFrameFixture(t)
	root, _ := extractFixture(t, ctx, conn)
	top, same, nested := byDOMID(root, "top-btn"), byDOMID(root, "same-btn"), byDOMID(root, "nested-in")
	active := func(expr string) string { return evalString(t, ctx, conn, expr) }
	topActive := func() string { return active(`document.activeElement.id || document.activeElement.tagName`) }
	frameActive := func(urlPart string) string {
		return frameString(t, ctx, conn, urlPart, `document.activeElement.id || document.activeElement.tagName`)
	}

	if err := Focus(ctx, conn, top); err != nil {
		t.Fatal(err)
	}
	if got := topActive(); got != "top-btn" {
		t.Fatalf("after Focus(top-btn): active element = %q", got)
	}

	// An element that is not focused: Blur does nothing, the focused one stays.
	if blurred, err := Blur(ctx, conn, same); err != nil || blurred {
		t.Errorf("Blur(same-btn, not focused) = %v, %v; want false, nil", blurred, err)
	}
	if got := topActive(); got != "top-btn" {
		t.Errorf("a Blur of another element moved focus: active = %q", got)
	}

	if blurred, err := Blur(ctx, conn, top); err != nil || !blurred {
		t.Errorf("Blur(top-btn) = %v, %v; want true, nil", blurred, err)
	}
	if got := topActive(); got != "BODY" {
		t.Errorf("after Blur(top-btn): active = %q, want BODY", got)
	}
	if blurred, err := Blur(ctx, conn, top); err != nil || blurred {
		t.Errorf("a second Blur(top-btn) = %v, %v; want false, nil", blurred, err)
	}

	// An element in a cross-origin, nested frame: judged against its own document.
	if err := Focus(ctx, conn, nested); err != nil {
		t.Fatal(err)
	}
	if got := frameValue(t, ctx, conn, "about:srcdoc", `document.activeElement.id||document.activeElement.tagName`); got != "nested-in" {
		t.Fatalf("after Focus(nested-in): the frame's active element = %q", got)
	}
	if blurred, err := Blur(ctx, conn, nested); err != nil || !blurred {
		t.Errorf("Blur(nested-in) = %v, %v; want true, nil", blurred, err)
	}
	if got := frameValue(t, ctx, conn, "about:srcdoc", `document.activeElement.id||document.activeElement.tagName`); got != "BODY" {
		t.Errorf("after Blur(nested-in): the frame's active element = %q, want BODY", got)
	}

	// A same-origin frame's button, too.
	if err := Focus(ctx, conn, same); err != nil {
		t.Fatal(err)
	}
	if got := frameActive("/same"); got != "same-btn" {
		t.Fatalf("after Focus(same-btn): the frame's active element = %q", got)
	}
	if blurred, err := Blur(ctx, conn, same); err != nil || !blurred {
		t.Errorf("Blur(same-btn) = %v, %v; want true, nil", blurred, err)
	}
	if got := frameActive("/same"); got != "BODY" {
		t.Errorf("after Blur(same-btn): the frame's active element = %q, want BODY", got)
	}

	// No target: the top document's focused element. A frame that held focus is
	// that element (its own document's active element is untouched by Blur above),
	// so the first call takes focus off the iframe; the second finds nothing.
	if blurred, err := BlurActive(ctx, conn); err != nil || !blurred {
		t.Errorf("BlurActive with the iframe focused = %v, %v; want true, nil", blurred, err)
	}
	if blurred, err := BlurActive(ctx, conn); err != nil || blurred {
		t.Errorf("BlurActive with nothing focused = %v, %v; want false, nil", blurred, err)
	}
	if err := Focus(ctx, conn, top); err != nil {
		t.Fatal(err)
	}
	if blurred, err := BlurActive(ctx, conn); err != nil || !blurred {
		t.Errorf("BlurActive = %v, %v; want true, nil", blurred, err)
	}
	if got := topActive(); got != "BODY" {
		t.Errorf("after BlurActive: active = %q, want BODY", got)
	}
}

// TestFocusLanded_Chrome: FocusLanded reports whether the element took focus,
// where Focus stays quiet about an element that cannot.
func TestFocusLanded_Chrome(t *testing.T) {
	ctx, conn, _, _ := loadFrameFixture(t)
	root, _ := extractFixture(t, ctx, conn)
	top, same, nested := byDOMID(root, "top-btn"), byDOMID(root, "same-btn"), byDOMID(root, "nested-in")
	html := func() *sightmap.ComponentNode {
		var found *sightmap.ComponentNode
		sightmap.Walk(root, func(n *sightmap.ComponentNode, _ int) bool {
			if n.Element != nil && n.Element.Tag == "html" && found == nil {
				found = n
			}
			return found == nil
		})
		return found
	}()
	if html == nil {
		t.Fatal("the extraction has no <html> node")
	}
	topActive := func() string {
		return evalString(t, ctx, conn, `document.activeElement.id || document.activeElement.tagName`)
	}

	// Controls in the page, a same-origin frame and a cross-origin nested frame.
	for name, n := range map[string]*sightmap.ComponentNode{"top-btn": top, "same-btn": same, "nested-in": nested} {
		if landed, err := FocusLanded(ctx, conn, n); err != nil || !landed {
			t.Errorf("FocusLanded(%s) = %v, %v; want true, nil", name, landed, err)
		}
	}

	// A disabled button exists but cannot take focus: not landed, no error, and
	// the lenient Focus says nothing either.
	evalString(t, ctx, conn, `(document.getElementById("top-btn").disabled = true, "")`)
	if err := Focus(ctx, conn, top); err != nil {
		t.Errorf("Focus of a disabled button = %v; want nil (lenient)", err)
	}
	if landed, err := FocusLanded(ctx, conn, top); err != nil || landed {
		t.Errorf("FocusLanded(disabled top-btn) = %v, %v; want false, nil", landed, err)
	}
	// <html> has no tabindex, so focus() leaves the body as the active element.
	if landed, err := FocusLanded(ctx, conn, html); err != nil || landed {
		t.Errorf("FocusLanded(<html>) = %v, %v; want false, nil (active = %s)", landed, err, topActive())
	}

	// Once enabled it lands again.
	evalString(t, ctx, conn, `(document.getElementById("top-btn").disabled = false, "")`)
	if landed, err := FocusLanded(ctx, conn, top); err != nil || !landed {
		t.Errorf("FocusLanded(re-enabled top-btn) = %v, %v; want true, nil", landed, err)
	}
	if got := topActive(); got != "top-btn" {
		t.Errorf("active = %q, want top-btn", got)
	}
}

// TestBlurBodyAndRoot_Chrome: the body is document.activeElement when nothing
// is focused, but a page can also focus <body> or <html> itself (with a
// tabindex), and Chrome then fires focus and blur events for it. Blur and
// BlurActive take focus off the element that was explicitly focused, and say
// nothing was focused when the body is only the fallback.
func TestBlurBodyAndRoot_Chrome(t *testing.T) {
	ctx, conn, _, _ := loadFrameFixture(t)
	// A session emulates page focus (the collector does the same); without it a
	// headless page is unfocused and focusing the body is a no-op.
	if _, err := conn.call(ctx, "Emulation.setFocusEmulationEnabled", map[string]interface{}{"enabled": true}); err != nil {
		t.Fatal(err)
	}
	root, _ := extractFixture(t, ctx, conn)
	byTag := func(tag string) *sightmap.ComponentNode {
		var found *sightmap.ComponentNode
		sightmap.Walk(root, func(n *sightmap.ComponentNode, _ int) bool {
			if n.Element != nil && n.Element.Tag == tag && found == nil {
				found = n
			}
			return found == nil
		})
		if found == nil {
			t.Fatalf("the extraction has no <%s> node", tag)
		}
		return found
	}
	eval := func(expr string) string { return evalString(t, ctx, conn, expr) }
	active := func() string { return eval(`document.activeElement.tagName`) }
	// Count the focus and blur events each of the two elements gets.
	eval(`(window.__ev = {}, ["body", "documentElement"].forEach(function (k) {
		var el = document[k];
		["focus", "blur"].forEach(function (type) {
			el.addEventListener(type, function () { window.__ev[k + ":" + type] = (window.__ev[k + ":" + type] || 0) + 1 });
		});
	}), "")`)
	events := func() string { return eval(`JSON.stringify(window.__ev)`) }
	body, html := byTag("body"), byTag("html")

	// Nothing focused: the body is only the fallback, so there is nothing to blur.
	if got := active(); got != "BODY" {
		t.Fatalf("before any focus: active = %q, want BODY", got)
	}
	if blurred, err := Blur(ctx, conn, body); err != nil || blurred {
		t.Errorf("Blur(body) as the fallback = %v, %v; want false, nil", blurred, err)
	}
	if blurred, err := BlurActive(ctx, conn); err != nil || blurred {
		t.Errorf("BlurActive with only the fallback body = %v, %v; want false, nil", blurred, err)
	}
	if got := events(); got != "{}" {
		t.Errorf("blurring the fallback body fired events: %s", got)
	}

	for _, c := range []struct {
		name, tag, key string
		node           *sightmap.ComponentNode
		viaActive      bool
	}{
		{"body", "BODY", "body", body, false},
		{"body, no target", "BODY", "body", body, true},
		{"html", "HTML", "documentElement", html, false},
		{"html, no target", "HTML", "documentElement", html, true},
	} {
		el := "document." + c.key
		eval(fmt.Sprintf(`(%s.setAttribute("tabindex", "0"), %s.focus(), window.__ev = {}, "")`, el, el))
		if got := active(); got != c.tag {
			t.Fatalf("%s: after focusing it, active = %q, want %s", c.name, got, c.tag)
		}
		var blurred bool
		var err error
		if c.viaActive {
			blurred, err = BlurActive(ctx, conn)
		} else {
			blurred, err = Blur(ctx, conn, c.node)
		}
		if err != nil || !blurred {
			t.Errorf("%s: blur of the explicitly focused element = %v, %v; want true, nil", c.name, blurred, err)
		}
		if got, want := events(), fmt.Sprintf(`{"%s:blur":1}`, c.key); got != want {
			t.Errorf("%s: events after the blur = %s, want %s", c.name, got, want)
		}
		if got := active(); got != "BODY" {
			t.Errorf("%s: after the blur, active = %q, want the BODY fallback", c.name, got)
		}
		eval(fmt.Sprintf(`(%s.removeAttribute("tabindex"), "")`, el))
	}
}
