package browser

import (
	"math"
	"reflect"
	"testing"
	"time"
)

func TestHumanPathEndsOnTargetAndTakesFittsTime(t *testing.T) {
	for seed := int64(1); seed <= 50; seed++ {
		from := Point{X: 100, Y: 100}
		h := NewHuman(seed, &from)
		to := Point{X: 700, Y: 450}
		pts := h.path(to, 40)
		if got := pts[len(pts)-1]; got != to {
			t.Fatalf("seed %d: path ends at %v, want %v", seed, got, to)
		}
		// About 700 px to a 40 px target: Fitts gives roughly 0.7 s, one or two strokes.
		dur := time.Duration(len(pts)) * frame
		if dur < 200*time.Millisecond || dur > 3*time.Second {
			t.Fatalf("seed %d: %d frames (%v)", seed, len(pts), dur)
		}
		// No teleporting: every frame moves a plausible distance.
		prev := from
		for i, p := range pts {
			if d := math.Hypot(p.X-prev.X, p.Y-prev.Y); d > 120 {
				t.Fatalf("seed %d: frame %d jumps %.0f px", seed, i, d)
			}
			prev = p
		}
	}
}

func TestHumanPathIsCurvedNotStraight(t *testing.T) {
	bowed := 0
	for seed := int64(1); seed <= 40; seed++ {
		from := Point{X: 0, Y: 0}
		h := NewHuman(seed, &from)
		maxOff := 0.0
		for _, p := range h.segment(from, Point{X: 400, Y: 0}, 40) {
			maxOff = math.Max(maxOff, math.Abs(p.Y))
		}
		if maxOff > 5 {
			bowed++
		}
	}
	if bowed < 20 {
		t.Fatalf("only %d of 40 strokes bow more than 5 px off the straight line", bowed)
	}
}

func TestHumanIsDeterministicPerSeed(t *testing.T) {
	c := Point{X: 10, Y: 20}
	a, b := NewHuman(7, &c), NewHuman(7, &c)
	if !reflect.DeepEqual(a.path(Point{X: 500, Y: 300}, 30), b.path(Point{X: 500, Y: 300}, 30)) {
		t.Fatal("same seed, different paths")
	}
	if a.keyGap('a') != b.keyGap('a') {
		t.Fatal("same seed, different key gaps")
	}
}

func TestHumanAimStaysWellInsideTarget(t *testing.T) {
	h := NewHuman(3, nil)
	for i := 0; i < 1000; i++ {
		p := h.aim(100, 50, 80, 20)
		if p.X < 80 || p.X > 120 || p.Y < 45 || p.Y > 55 {
			t.Fatalf("aim %v outside the middle half of an 80x20 box at (100,50)", p)
		}
	}
}

func TestHumanUnknownCursorStartsNearby(t *testing.T) {
	h := NewHuman(5, nil)
	to := Point{X: 640, Y: 400}
	pts := h.path(to, 40)
	if d := math.Hypot(pts[0].X-to.X, pts[0].Y-to.Y); d < 50 || d > 500 {
		t.Fatalf("first point %v is %.0f px from the target", pts[0], d)
	}
}
