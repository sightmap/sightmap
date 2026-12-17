package browser

// Real-Chrome tests of a pointer action on a field that sits under a fixed page
// header. Opt-in: SIGHTMAP_CHROME_E2E=1 (uses FindChrome, or SIGHTMAP_CHROME).

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/sightmap/sightmap/go/sightmap"
)

// A page with a 74 px header fixed to the top, and a form below it. scrollTo
// leaves the first field at y=12: inside the viewport, so a visibility check
// against the viewport alone finds it fully visible, and under the header, so a
// click on its center lands on the header.
const fixedHeaderPage = `<!doctype html><html><head><style>
header { position:fixed; top:0; left:0; right:0; height:74px; background:#123; z-index:10 }
</style></head><body style="margin:0;height:3000px">
<header>Shop</header>
<input id="first" type="text" style="position:absolute;left:20px;top:1000px;width:240px;height:30px">
<input id="second" type="text" style="position:absolute;left:20px;top:1060px;width:240px;height:30px">
<button id="btn" style="position:absolute;left:20px;top:1120px;width:120px;height:30px"
  onclick="document.body.dataset.clicked=(+document.body.dataset.clicked||0)+1">Go</button>
</body></html>`

// fixedHeaderScrolled loads the page and scrolls it so the field with the given
// DOM id sits at y=12 in the viewport, under the header.
func fixedHeaderScrolled(t *testing.T, field string) (context.Context, *CDPConn, *sightmap.ComponentNode) {
	t.Helper()
	ctx, conn := fullPageChrome(t)
	if err := NavigateAndWaitIdle(ctx, conn, "data:text/html;charset=utf-8,"+url.PathEscape(fixedHeaderPage), 5*time.Second); err != nil {
		t.Fatal(err)
	}
	root, _ := extractFixture(t, ctx, conn)
	evalString(t, ctx, conn, fmt.Sprintf(`window.scrollTo(0, document.getElementById(%q).getBoundingClientRect().top + scrollY - 12); ''`, field))
	if got := evalString(t, ctx, conn, fmt.Sprintf(`String(Math.round(document.getElementById(%q).getBoundingClientRect().top))`, field)); got != "12" {
		t.Fatalf("setup: field %s is at y=%s, want 12", field, got)
	}
	return ctx, conn, root
}

// TestClickScrollsAFieldOutFromUnderAFixedHeader_Chrome clicks a field that is
// inside the viewport but under the fixed header. It used to count as fully
// visible, was not scrolled, and the click failed as "covered by another
// element". It must be scrolled clear of the header and clicked.
func TestClickScrollsAFieldOutFromUnderAFixedHeader_Chrome(t *testing.T) {
	ctx, conn, root := fixedHeaderScrolled(t, "first")
	if _, _, err := Click(ctx, conn, byDOMID(root, "first")); err != nil {
		t.Fatalf("click on a field under a fixed header: %v", err)
	}
	if got := evalString(t, ctx, conn, `document.activeElement && document.activeElement.id`); got != "first" {
		t.Errorf("focused element = %q after the click, want first", got)
	}
	if got := evalString(t, ctx, conn, `String(document.getElementById('first').getBoundingClientRect().top >= 74)`); got != "true" {
		t.Errorf("the field is still under the header after the click")
	}
}

// TestFillScrollsAFieldOutFromUnderAFixedHeader_Chrome is the same through Fill.
func TestFillScrollsAFieldOutFromUnderAFixedHeader_Chrome(t *testing.T) {
	ctx, conn, root := fixedHeaderScrolled(t, "second")
	if err := Fill(ctx, conn, byDOMID(root, "second"), "hello"); err != nil {
		t.Fatalf("fill on a field under a fixed header: %v", err)
	}
	if got := evalString(t, ctx, conn, `document.getElementById('second').value`); got != "hello" {
		t.Errorf("value = %q, want hello", got)
	}
}

// recordPointerEvents notes every pointer event the page receives, by target id,
// in body's data-events, in the capture phase so nothing stops it being seen.
const recordPointerEvents = `['mousedown','mouseup','click'].forEach(n => document.addEventListener(n, e => {
  document.body.dataset.events = (document.body.dataset.events || '') + n + ':' + (e.target.id || e.target.tagName) + ',';
}, true)); ''`

const coverPage = `const c=document.createElement('div');c.id='overlay';c.style.cssText='position:fixed;inset:0;z-index:20;background:#fff';document.body.appendChild(c);''`

// TestClickStillReportsAFullyCoveredField_Chrome keeps the existing error: a field
// that no scroll can bring out from under an overlay is reported, not clicked.
// No pointer event reaches the field or the overlay, and the page is where it was.
func TestClickStillReportsAFullyCoveredField_Chrome(t *testing.T) {
	ctx, conn, root := fixedHeaderScrolled(t, "first")
	evalString(t, ctx, conn, coverPage)
	evalString(t, ctx, conn, recordPointerEvents)
	before := evalString(t, ctx, conn, `String(scrollY)`)
	_, _, err := Click(ctx, conn, byDOMID(root, "first"))
	if err == nil || !strings.Contains(err.Error(), "covered by another element") {
		t.Fatalf("click under a full-page overlay: err = %v, want the covered-by-another-element error", err)
	}
	if got := evalString(t, ctx, conn, `document.body.dataset.events||""`); got != "" {
		t.Errorf("a covered click reached the page: events = %q, want none (not the field, not the overlay)", got)
	}
	if got := evalString(t, ctx, conn, `String(scrollY)`); got != before {
		t.Errorf("window scrollY = %s after the failed click, want %s (the failed retries moved the page)", got, before)
	}
}

// A field in a scrolling column that is fully visible, with a full-page overlay
// over it: the failed click leaves the column and the window where they were.
const scrollerPage = `<!doctype html><html><head><style>
header { position:fixed; top:0; left:0; right:0; height:74px; background:#123; z-index:10 }
#col { position:absolute; left:20px; top:300px; width:300px; height:300px; overflow:auto }
</style></head><body style="margin:0;height:3000px">
<header>Shop</header>
<div id="col"><div style="height:1000px;position:relative">
<input id="inner" type="text" style="position:absolute;left:10px;top:150px;width:200px;height:30px"></div></div>
</body></html>`

func TestFailedClickLeavesScrollPositionsAlone_Chrome(t *testing.T) {
	ctx, conn := fullPageChrome(t)
	if err := NavigateAndWaitIdle(ctx, conn, "data:text/html;charset=utf-8,"+url.PathEscape(scrollerPage), 5*time.Second); err != nil {
		t.Fatal(err)
	}
	root, _ := extractFixture(t, ctx, conn)
	evalString(t, ctx, conn, `window.scrollTo(0, 20); document.getElementById('col').scrollTop = 70; ''`)
	pos := `scrollY + ',' + document.getElementById('col').scrollTop`
	before := evalString(t, ctx, conn, pos)
	if before != "20,70" {
		t.Fatalf("setup: scroll positions = %s, want 20,70", before)
	}
	if got := evalString(t, ctx, conn, `String(document.getElementById('inner').getBoundingClientRect().top)`); got != "360" {
		t.Fatalf("setup: the field is at y=%s, want 360 (fully visible)", got)
	}
	evalString(t, ctx, conn, coverPage)
	evalString(t, ctx, conn, recordPointerEvents)
	_, _, err := Click(ctx, conn, byDOMID(root, "inner"))
	if err == nil || !strings.Contains(err.Error(), "covered by another element") {
		t.Fatalf("click under a full-page overlay: err = %v, want the covered-by-another-element error", err)
	}
	if got := evalString(t, ctx, conn, pos); got != before {
		t.Errorf("scroll positions (window, column) = %s after the failed click, want %s", got, before)
	}
	if got := evalString(t, ctx, conn, `document.body.dataset.events||""`); got != "" {
		t.Errorf("a covered click reached the page: events = %q", got)
	}
}
