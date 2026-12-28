package browser

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/sightmap/sightmap/go/sightmap"
)

// dragRecorder fakes the page side of a drag: __smDragPrepare answers with
// prep, the target's bounds lookup answers with toBounds, and every mouse event
// is recorded in order.
type dragRecorder struct {
	mu     sync.Mutex
	mouse  []map[string]interface{}
	prep   string
	to     string
	drop   string // __smDropCheck answer; default: the target is hit
	script []string
	// held is the page's held-drag record as JSON ("" when no drag is held),
	// kept the way the page keeps window.__smDragHeld.
	held string
	// mouseAtDelete is how many mouse events had been sent when the held-drag
	// record was deleted (-1 until it is): a release must precede the delete, so
	// a failed release leaves the record for a retry.
	mouseAtDelete int
	// onMouse, when set, runs after each recorded mouse event with the count so far.
	onMouse func(n int)
}

// prepareCall is the first __smDragPrepare call the page saw ("" if none): a
// drag asks the page whether one is held before it prepares.
func (d *dragRecorder) prepareCall() string {
	for _, c := range d.script {
		if strings.HasPrefix(c, "__smDragPrepare") {
			return c
		}
	}
	return ""
}

func (d *dragRecorder) conn(t *testing.T) *CDPConn {
	return newFakeCDP(t, func(method string, params json.RawMessage) json.RawMessage {
		d.mu.Lock()
		defer d.mu.Unlock()
		switch method {
		case "Input.dispatchMouseEvent":
			var ev map[string]interface{}
			json.Unmarshal(params, &ev)
			d.mouse = append(d.mouse, ev)
			if d.onMouse != nil {
				d.onMouse(len(d.mouse))
			}
		case "Runtime.evaluate":
			var p struct {
				Expression string `json:"expression"`
			}
			json.Unmarshal(params, &p)
			call := p.Expression[strings.LastIndex(p.Expression, "\n")+1:]
			d.script = append(d.script, call)
			value := d.to
			switch {
			case strings.HasPrefix(call, "__smDragPrepare"):
				value = d.prep
			case strings.HasPrefix(call, "!!window."+heldDragKey):
				value = strconv.FormatBool(d.held != "")
			case strings.HasPrefix(call, "window."+heldDragKey+" = "):
				var x, y int
				fmt.Sscanf(call, "window."+heldDragKey+" = {X: %d, Y: %d}; 1", &x, &y)
				d.held = fmt.Sprintf(`{"X":%d,"Y":%d}`, x, y)
				value = "1"
			case strings.HasPrefix(call, "window."+heldDragKey+" || null"):
				value = d.held
				if value == "" {
					value = "null"
				}
			case strings.HasPrefix(call, "delete window."+heldDragKey):
				d.held = ""
				d.mouseAtDelete = len(d.mouse)
				value = "1"
			case strings.HasPrefix(call, "__smDropCheck"):
				value = d.drop
				if value == "" {
					value = `{"hit":true,"covered":""}`
				}
			}
			return json.RawMessage(`{"result":{"type":"object","value":` + value + `}}`)
		}
		return json.RawMessage(`{}`)
	})
}

const testDragPrep = `{"view":{"width":1280,"height":800},"x":200,"y":140,"hit":true}`

func TestDragWith_Delta(t *testing.T) {
	defer func(d time.Duration) { dragStepDelay = d }(dragStepDelay)
	dragStepDelay = 0
	rec := &dragRecorder{prep: testDragPrep}
	conn := rec.conn(t)

	src := &sightmap.ComponentNode{Id: "7"}
	if err := DragWith(context.Background(), conn, src, DragOptions{DeltaX: 100, DeltaY: 40}); err != nil {
		t.Fatal(err)
	}

	if !strings.HasPrefix(rec.prepareCall(), `__smDragPrepare("[data-sightmap-id=\"7\"]", null, null)`) {
		t.Errorf("prepare call = %q", rec.prepareCall())
	}
	// move, press, 10 moves, release.
	if len(rec.mouse) != 13 {
		t.Fatalf("got %d mouse events, want 13", len(rec.mouse))
	}
	check := func(i int, typ string, x, y, buttons float64) {
		t.Helper()
		e := rec.mouse[i]
		if e["type"] != typ || e["x"] != x || e["y"] != y || e["buttons"] != buttons {
			t.Errorf("event %d = %v, want %s (%v,%v) buttons=%v", i, e, typ, x, y, buttons)
		}
	}
	check(0, "mouseMoved", 200, 140, 0)
	check(1, "mousePressed", 200, 140, 1)
	if rec.mouse[1]["button"] != "left" || rec.mouse[1]["clickCount"] != float64(1) {
		t.Errorf("press = %v", rec.mouse[1])
	}
	for i := 1; i <= 10; i++ {
		check(1+i, "mouseMoved", float64(200+10*i), float64(140+4*i), 1)
		if rec.mouse[1+i]["button"] != "left" {
			t.Errorf("move %d: button = %v, want left", i, rec.mouse[1+i]["button"])
		}
	}
	check(12, "mouseReleased", 300, 180, 0)
}

func TestDragWith_StepsAndOffset(t *testing.T) {
	defer func(d time.Duration) { dragStepDelay = d }(dragStepDelay)
	dragStepDelay = 0
	rec := &dragRecorder{prep: testDragPrep}
	conn := rec.conn(t)

	src := &sightmap.ComponentNode{Id: "7"}
	err := DragWith(context.Background(), conn, src, DragOptions{Steps: 3, FromOffset: &[2]int{12, 9}, DeltaX: 30})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rec.prepareCall(), ", 12, 9)") {
		t.Errorf("offset not passed to the page: %q", rec.prepareCall())
	}
	if len(rec.mouse) != 3+3 {
		t.Fatalf("got %d mouse events, want 6", len(rec.mouse))
	}
	if x := rec.mouse[len(rec.mouse)-1]["x"]; x != float64(230) {
		t.Errorf("release x = %v, want 230", x)
	}
}

func TestDragWith_ToTarget(t *testing.T) {
	defer func(d time.Duration) { dragStepDelay = d }(dragStepDelay)
	dragStepDelay = 0
	// Target box: x 500..700, y 300..400.
	for _, tc := range []struct {
		pos  string
		x, y float64
	}{
		{"", 600, 350},
		{"center", 600, 350},
		{"above", 600, 304},
		{"below", 600, 396},
	} {
		t.Run("position="+tc.pos, func(t *testing.T) {
			rec := &dragRecorder{prep: testDragPrep, to: `{"x":500,"y":300,"width":200,"height":100}`}
			conn := rec.conn(t)
			err := DragWith(context.Background(), conn, &sightmap.ComponentNode{Id: "7"},
				DragOptions{To: &sightmap.ComponentNode{Id: "9"}, ToPosition: tc.pos})
			if err != nil {
				t.Fatal(err)
			}
			if last := rec.script[len(rec.script)-1]; !strings.Contains(last, `data-sightmap-id=\"9\"`) {
				t.Errorf("target not looked up: %q", last)
			}
			rel := rec.mouse[len(rec.mouse)-1]
			if rel["type"] != "mouseReleased" || rel["x"] != tc.x || rel["y"] != tc.y {
				t.Errorf("release = %v, want (%v,%v)", rel, tc.x, tc.y)
			}
		})
	}
}

// A drop point that is inside the target's box but clipped or covered (the
// page's elementFromPoint says something else is there) fails before any mouse
// event, naming what is in the way.
func TestDragWith_DropPointCovered(t *testing.T) {
	defer func(d time.Duration) { dragStepDelay = d }(dragStepDelay)
	dragStepDelay = 0
	rec := &dragRecorder{
		prep: testDragPrep,
		to:   `{"x":500,"y":61,"width":200,"height":100}`,
		drop: `{"hit":false,"covered":"header[data-component=ColumnHeader]"}`,
	}
	conn := rec.conn(t)
	err := DragWith(context.Background(), conn, &sightmap.ComponentNode{Id: "7"},
		DragOptions{To: &sightmap.ComponentNode{Id: "9"}, ToPosition: "above"})
	if err == nil {
		t.Fatal("want an error")
	}
	for _, want := range []string{"(600,65)", "not over the target", "ColumnHeader", "top edge"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q lacks %q", err, want)
		}
	}
	if len(rec.mouse) != 0 {
		t.Errorf("sent %d mouse events before failing", len(rec.mouse))
	}
	// The check asks about the drop point and the target it was given.
	last := rec.script[len(rec.script)-1]
	if !strings.HasPrefix(last, `__smDropCheck("[data-sightmap-id=\"9\"]", 600, 65)`) {
		t.Errorf("drop check call = %q", last)
	}
}

// A start point that is not over the source (covered, or clipped by an overflow
// ancestor) fails before any mouse event.
func TestDragWith_StartCovered(t *testing.T) {
	defer func(d time.Duration) { dragStepDelay = d }(dragStepDelay)
	dragStepDelay = 0
	rec := &dragRecorder{prep: strings.Replace(testDragPrep, `"hit":true`, `"hit":false`, 1)}
	conn := rec.conn(t)
	err := DragWith(context.Background(), conn, &sightmap.ComponentNode{Id: "7"}, DragOptions{DeltaX: 10})
	if err == nil || !strings.Contains(err.Error(), "not over the source") {
		t.Fatalf("err = %v", err)
	}
	if len(rec.mouse) != 0 {
		t.Errorf("sent %d mouse events before failing", len(rec.mouse))
	}
}

func TestDragWith_Errors(t *testing.T) {
	defer func(d time.Duration) { dragStepDelay = d }(dragStepDelay)
	dragStepDelay = 0
	to := &sightmap.ComponentNode{Id: "9"}
	for name, tc := range map[string]struct {
		opts DragOptions
		prep string
		want string
	}{
		"no destination":  {DragOptions{}, testDragPrep, "nowhere to drag"},
		"both":            {DragOptions{To: to, DeltaX: 5}, testDragPrep, "not both"},
		"bad steps":       {DragOptions{DeltaX: 5, Steps: -1}, testDragPrep, "steps"},
		"bad position":    {DragOptions{To: to, ToPosition: "left"}, testDragPrep, "unknown drop position"},
		"position+delta":  {DragOptions{DeltaX: 5, ToPosition: "above"}, testDragPrep, "needs a target"},
		"source gone":     {DragOptions{DeltaX: 5}, `null`, "not found"},
		"drop off screen": {DragOptions{DeltaX: 5000}, testDragPrep, "outside the 1280x800 viewport"},
	} {
		t.Run(name, func(t *testing.T) {
			rec := &dragRecorder{prep: tc.prep, to: `{"x":500,"y":300,"width":200,"height":100}`}
			conn := rec.conn(t)
			err := DragWith(context.Background(), conn, &sightmap.ComponentNode{Id: "7"}, tc.opts)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want it to contain %q", err, tc.want)
			}
			if len(rec.mouse) != 0 {
				t.Errorf("sent %d mouse events before failing", len(rec.mouse))
			}
		})
	}
}

// A drag that fails after the press still releases the button, even though the
// context that failed it is canceled.
func TestDragWith_ReleasesAfterMidDragFailure(t *testing.T) {
	defer func(d time.Duration) { dragStepDelay = d }(dragStepDelay)
	dragStepDelay = time.Millisecond
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	rec := &dragRecorder{prep: testDragPrep}
	rec.onMouse = func(n int) {
		if n == 5 { // move, press, then three drag moves
			cancel()
		}
	}
	conn := rec.conn(t)
	err := DragWith(ctx, conn, &sightmap.ComponentNode{Id: "7"}, DragOptions{DeltaX: 100, DeltaY: 40})
	if err == nil {
		t.Fatal("want an error from the canceled drag")
	}
	rec.mu.Lock()
	defer rec.mu.Unlock()
	last := rec.mouse[len(rec.mouse)-1]
	if last["type"] != "mouseReleased" || last["buttons"] != float64(0) {
		t.Fatalf("last event = %v, want a mouseReleased with no buttons held", last)
	}
}

// A held drag walks through hold, a refused second hold, release and a refused
// second release, with the page's record and the mouse events checked at each
// step.
func TestDragHold_HoldAndRelease(t *testing.T) {
	defer func(d time.Duration) { dragStepDelay = d }(dragStepDelay)
	dragStepDelay = 0
	rec := &dragRecorder{prep: testDragPrep, mouseAtDelete: -1}
	conn := rec.conn(t)
	ctx := context.Background()
	src := &sightmap.ComponentNode{Id: "7"}
	opts := DragOptions{DeltaX: 100, DeltaY: 40}

	// move, press and 10 moves; the button is still down and the point is recorded.
	x, y, err := DragHold(ctx, conn, src, opts)
	if err != nil || x != 300 || y != 180 {
		t.Fatalf("DragHold = (%d,%d), %v; want (300,180), nil", x, y, err)
	}
	rec.mu.Lock()
	n, last, held := len(rec.mouse), rec.mouse[len(rec.mouse)-1], rec.held
	rec.mu.Unlock()
	if n != 12 {
		t.Fatalf("hold sent %d mouse events, want 12", n)
	}
	if last["type"] != "mouseMoved" || last["buttons"] != float64(1) {
		t.Errorf("last event after hold = %v, want a mouseMoved with the button down", last)
	}
	if held != `{"X":300,"Y":180}` {
		t.Errorf("held record = %q", held)
	}
	if h, err := DragHeld(ctx, conn); err != nil || !h {
		t.Errorf("DragHeld = %v, %v; want true", h, err)
	}

	// A second hold is refused before any mouse event.
	if _, _, err := DragHold(ctx, conn, src, opts); err == nil || !strings.Contains(err.Error(), "already held") {
		t.Errorf("second DragHold = %v, want an already-held error", err)
	}
	rec.mu.Lock()
	n = len(rec.mouse)
	rec.mu.Unlock()
	if n != 12 {
		t.Errorf("refused hold sent %d mouse events, want 12 in all", n)
	}

	// Release lets go at the held point and clears the record.
	x, y, err = ReleaseDrag(ctx, conn)
	if err != nil || x != 300 || y != 180 {
		t.Fatalf("ReleaseDrag = (%d,%d), %v; want (300,180), nil", x, y, err)
	}
	rec.mu.Lock()
	rel, held, n := rec.mouse[len(rec.mouse)-1], rec.held, len(rec.mouse)
	rec.mu.Unlock()
	if rel["type"] != "mouseReleased" || rel["x"] != float64(300) || rel["y"] != float64(180) || rel["buttons"] != float64(0) {
		t.Errorf("release event = %v, want mouseReleased at (300,180) with no buttons", rel)
	}
	if held != "" {
		t.Errorf("held record after release = %q, want none", held)
	}
	// The record is deleted only after the mouse-up went out, so a release that
	// fails leaves it for a retry.
	rec.mu.Lock()
	atDelete := rec.mouseAtDelete
	rec.mu.Unlock()
	if atDelete != n {
		t.Errorf("the record was deleted after %d mouse events, want %d (after the release)", atDelete, n)
	}

	// Nothing held now: release says so and sends nothing.
	if _, _, err := ReleaseDrag(ctx, conn); err == nil || !strings.Contains(err.Error(), "no drag is held") {
		t.Errorf("second ReleaseDrag = %v, want a no-drag-held error", err)
	}
	rec.mu.Lock()
	after := len(rec.mouse)
	rec.mu.Unlock()
	if after != n {
		t.Errorf("release with nothing held sent %d mouse events", after-n)
	}
}

// A drag of its own on a tab with a held drag would press and release under it,
// so it is refused before any mouse event, and the hold survives it.
func TestDragWith_RefusedWhileHeld(t *testing.T) {
	defer func(d time.Duration) { dragStepDelay = d }(dragStepDelay)
	dragStepDelay = 0
	rec := &dragRecorder{prep: testDragPrep}
	conn := rec.conn(t)
	ctx := context.Background()
	src := &sightmap.ComponentNode{Id: "7"}
	opts := DragOptions{DeltaX: 100, DeltaY: 40}

	if _, _, err := DragHold(ctx, conn, src, opts); err != nil {
		t.Fatal(err)
	}
	rec.mu.Lock()
	before := len(rec.mouse)
	rec.mu.Unlock()

	err := DragWith(ctx, conn, src, opts)
	if err == nil || err.Error() != "drag: a drag is held; release it first (`drag --release`)" {
		t.Fatalf("DragWith while held = %v", err)
	}
	rec.mu.Lock()
	after, held := len(rec.mouse), rec.held
	rec.mu.Unlock()
	if after != before {
		t.Errorf("a refused drag sent %d mouse events", after-before)
	}
	if held != `{"X":300,"Y":180}` {
		t.Errorf("the held record was disturbed: %q", held)
	}

	// Once released, a plain drag runs again.
	if _, _, err := ReleaseDrag(ctx, conn); err != nil {
		t.Fatal(err)
	}
	if err := DragWith(ctx, conn, src, opts); err != nil {
		t.Errorf("DragWith after release = %v", err)
	}
}
