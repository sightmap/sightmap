package browser

// Real-Chrome tests of where a pointer action lands: a hover on an element below
// the fold, and a click on a button inside a panel that is still sliding in.
// Opt-in: SIGHTMAP_CHROME_E2E=1 (uses FindChrome, or SIGHTMAP_CHROME).

import (
	"github.com/sightmap/sightmap/go/sightmap"
	"net/url"
	"strings"
	"testing"
	"time"
)

// A card far below the fold whose button shows only while the card is hovered
// (opacity 0 until :hover, as a shop grid's quick-add does), and a panel that
// slides in from off the right edge over 500 ms when opened, with a close button
// at its top right. (__smMoving's CSS-animation half is covered by the jsdom tests.)
const pointerReachPage = `<!doctype html><html><head><style>
#card { position:absolute; left:20px; top:1600px; width:200px; height:200px; background:#eee }
#card .quick { opacity:0 }
#card:hover .quick { opacity:1 }
#panel { position:fixed; top:0; right:-300px; width:300px; height:100%; background:#fff }
#close { position:absolute; top:10px; right:10px; width:40px; height:30px }
</style></head><body style="margin:0;height:3000px">
<button id="open" style="position:absolute;left:10px;top:10px;width:80px;height:30px"
  onclick="slideIn()">Open</button>
<div id="card"><button class="quick" id="quick">Add</button></div>
<div id="panel"><button id="close"
  onclick="document.body.dataset.closed=(+document.body.dataset.closed||0)+1">X</button></div>
<script>
// The slide is driven by a timer, not a CSS transition: this test's headless
// Chrome advances CSS animations only when it produces a frame, which it may
// not do for seconds on a loaded machine. A timer moves the box regardless.
function slideIn() {
  const p = document.getElementById('panel'), t0 = Date.now();
  const step = () => { const k = Math.min(1, (Date.now() - t0) / 500);
    p.style.right = (-300 * (1 - k)) + 'px'; if (k < 1) setTimeout(step, 16); };
  step();
}
document.getElementById('card').addEventListener('mouseover', () => { document.body.dataset.hovered = 'yes' });
</script>
</body></html>`

// TestHoverScrollsBelowTheFold_Chrome hovers a card whose center is far below
// the viewport. Before, Hover sent the mouse to the card's off-screen center:
// the page saw nothing and the command reported success. It must reach the card
// the way Click does, so the card's hover state shows.
func TestHoverScrollsBelowTheFold_Chrome(t *testing.T) {
	ctx, conn := fullPageChrome(t)
	if err := NavigateAndWaitIdle(ctx, conn, "data:text/html;charset=utf-8,"+url.PathEscape(pointerReachPage), 5*time.Second); err != nil {
		t.Fatal(err)
	}
	root, _ := extractFixture(t, ctx, conn)
	if err := Hover(ctx, conn, byDOMID(root, "card")); err != nil {
		t.Fatal(err)
	}
	if got := evalString(t, ctx, conn, `document.body.dataset.hovered||""`); got != "yes" {
		t.Fatalf("the card never saw the pointer (hovered=%q)", got)
	}
	if got := evalString(t, ctx, conn, `getComputedStyle(document.getElementById('quick')).opacity`); got != "1" {
		t.Errorf("the hover-only button's opacity = %q after the hover, want 1", got)
	}
}

// TestClickWaitsForSlideIn_Chrome opens a panel that slides in over 500 ms and
// clicks its close button at once. Measured on the panel's first frame the
// button is off the right edge (but already reads visible: opacity and display
// are final), and the click failed with "could not be scrolled into the
// viewport". The click must wait for the box to stop moving and land.
func TestClickWaitsForSlideIn_Chrome(t *testing.T) {
	ctx, conn := fullPageChrome(t)
	if err := NavigateAndWaitIdle(ctx, conn, "data:text/html;charset=utf-8,"+url.PathEscape(pointerReachPage), 5*time.Second); err != nil {
		t.Fatal(err)
	}
	root, _ := extractFixture(t, ctx, conn)
	if _, _, err := Click(ctx, conn, byDOMID(root, "open")); err != nil {
		t.Fatal(err)
	}
	// The button's box is off screen right after the open.
	if got := evalString(t, ctx, conn, `String(document.getElementById('close').getBoundingClientRect().left >= innerWidth - 40)`); got != "true" {
		t.Skipf("the panel was already in place when measured (left edge check = %s); the race can't be shown", got)
	}
	if _, _, err := Click(ctx, conn, byDOMID(root, "close")); err != nil {
		if strings.Contains(err.Error(), "viewport") {
			t.Fatalf("click on a sliding-in button measured it mid-slide: %v", err)
		}
		t.Fatal(err)
	}
	if got := evalString(t, ctx, conn, `document.body.dataset.closed||"0"`); got != "1" {
		t.Errorf("close clicks = %q, want 1", got)
	}
}

// A button inside an open shadow root. elementFromPoint returns the shadow host
// for a point inside the shadow tree, and contains() does not cross the boundary,
// so the hit test took an unobstructed target for a covered one and the pointer
// never moved. A real overlay over the same button must still be reported.
const shadowReachPage = `<!doctype html><html><body style="margin:0">
<div id="host" style="position:absolute;left:20px;top:20px;width:200px;height:60px"></div>
<div id="cover" style="position:absolute;left:0;top:0;width:300px;height:120px;display:none;background:#fff"></div>
<script>
const sr = document.getElementById('host').attachShadow({mode:'open'});
sr.innerHTML = '<button id="inner" style="width:200px;height:60px">Hover me</button>';
sr.getElementById('inner').addEventListener('mouseover', () => { document.body.dataset.hovered = 'yes' });
</script>
</body></html>`

func TestHoverReachesATargetInAnOpenShadowRoot_Chrome(t *testing.T) {
	ctx, conn := fullPageChrome(t)
	if err := NavigateAndWaitIdle(ctx, conn, "data:text/html;charset=utf-8,"+url.PathEscape(shadowReachPage), 5*time.Second); err != nil {
		t.Fatal(err)
	}
	root, _ := extractFixture(t, ctx, conn)
	var inner *sightmap.ComponentNode
	sightmap.Walk(root, func(n *sightmap.ComponentNode, _ int) bool {
		if n.Element != nil && n.Element.Attrs["id"] == "inner" {
			inner = n
		}
		return inner == nil
	})
	if inner == nil {
		t.Skip("extraction does not reach the button inside the shadow root; nothing to hover")
	}
	if err := Hover(ctx, conn, inner); err != nil {
		t.Fatalf("an unobstructed target in a shadow root was reported unreachable: %v", err)
	}
	if got := evalString(t, ctx, conn, `document.body.dataset.hovered||""`); got != "yes" {
		t.Fatalf("the shadow button never saw the pointer (hovered=%q)", got)
	}

	// Now cover it: a real overlay must still stop the pointer.
	evalString(t, ctx, conn, `document.body.dataset.hovered=''; document.getElementById('cover').style.display='block'; ''`)
	if err := Hover(ctx, conn, inner); err == nil {
		t.Fatalf("a covered shadow target was hovered anyway")
	}
}
