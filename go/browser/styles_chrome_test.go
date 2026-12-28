package browser

import (
	"testing"
)

// TestComputedStyles_Chrome reads styles for controls in the top page and in
// the same-origin, cross-origin and nested frames of the frame fixture, in one
// call: ids are grouped by the frame that minted them, each frame is asked once,
// and an id whose element is gone is left out.
//
// Opt-in: SIGHTMAP_CHROME_E2E=1 (uses FindChrome, or SIGHTMAP_CHROME).
func TestComputedStyles_Chrome(t *testing.T) {
	ctx, conn, _, _ := loadFrameFixture(t)
	root, _ := extractFixture(t, ctx, conn)

	ids := map[string]string{}
	for _, d := range []string{"top-btn", "same-btn", "nested-btn", "nested-in"} {
		n := byDOMID(root, d)
		if n == nil {
			t.Fatalf("no node for %s", d)
		}
		ids[d] = n.Id
	}
	got, err := ComputedStyles(ctx, conn, []string{ids["top-btn"], ids["same-btn"], ids["nested-btn"], ids["nested-in"], "1_9999"}, []string{"position", "width"})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"top-btn": "100px", "same-btn": "100px", "nested-btn": "100px", "nested-in": "150px"}
	for d, w := range want {
		s, ok := got[ids[d]]
		if !ok {
			t.Errorf("%s (%s): no styles in %v", d, ids[d], got)
			continue
		}
		if s["width"] != w || s["position"] != "absolute" {
			t.Errorf("%s: styles = %v, want width %s, position absolute", d, s, w)
		}
	}
	if _, ok := got["1_9999"]; ok {
		t.Error("an id with no element has styles")
	}
}
