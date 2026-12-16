package browser

// Real-Chrome test of the Focus, Blur and BlurActive actions.
// Opt-in: SIGHTMAP_CHROME_E2E=1 (uses FindChrome, or SIGHTMAP_CHROME).

import "testing"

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
