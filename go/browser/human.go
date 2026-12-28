package browser

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"time"
	"unicode"
)

// Human makes a connection's input look like a person's (the --human flag): the pointer travels
// to its target along a curved, eased path instead of jumping there, a click is pressed and held
// for a moment, a target below the fold is scrolled to in eased flicks rather than in one jump,
// and typing has a rhythm. It changes how an action is carried out, never what it does: the
// target, the hit test and the checks are the same as without it.
//
// Everything random comes from one seeded source, so a run with the same seed moves the same way.
// The pointer's position is not something Chrome reports, so the caller supplies where the last
// command left it (the session daemon keeps it between commands) and reads it back afterwards.
type Human struct {
	rng    *rand.Rand
	cursor Point
	known  bool
	// sleep waits between input events; tests replace it.
	sleep func(ctx context.Context, d time.Duration) error
	// OnInput, when set, hears every input event as it is sent: each pointer position, press and
	// release, scroll step and keystroke (never the text typed). A viewer draws the pointer from
	// it, since a screenshot does not show a pointer that CDP moves.
	OnInput func(InputEvent)
}

// InputEvent is one input a Human sent, at T (Unix milliseconds) and the pointer's position in
// top-page viewport CSS pixels. Type is move, down, up, scroll (DY is the step, in pixels) or key.
// A key event never says which key.
type InputEvent struct {
	T    int64   `json:"t"`
	Type string  `json:"type"`
	X    float64 `json:"x"`
	Y    float64 `json:"y"`
	DY   float64 `json:"dy,omitempty"`
}

// emit reports an input event at the pointer's current position.
func (h *Human) emit(typ string, dy float64) {
	if h.OnInput == nil {
		return
	}
	h.OnInput(InputEvent{T: time.Now().UnixMilli(), Type: typ, X: h.cursor.X, Y: h.cursor.Y, DY: dy})
}

// Point is a position in top-page viewport CSS pixels.
type Point struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// NewHuman returns a Human seeded with seed. cursor is where the pointer was left, nil when that
// is not known (the first command of a session).
func NewHuman(seed int64, cursor *Point) *Human {
	h := &Human{rng: rand.New(rand.NewSource(seed)), sleep: sleepCtx}
	if cursor != nil {
		h.cursor, h.known = *cursor, true
	}
	return h
}

// Cursor is where the pointer is now, and whether that is known.
func (h *Human) Cursor() (Point, bool) { return h.cursor, h.known }

// SetHuman makes the connection's pointer, scroll and typing actions human-like; nil turns that
// off.
func (c *CDPConn) SetHuman(h *Human) { c.human = h }

// frame is the interval between pointer and scroll events, about one display frame.
const frame = 16 * time.Millisecond

// lognormal draws a duration whose median is median, spread by sigma (on the log scale).
func (h *Human) lognormal(median time.Duration, sigma float64) time.Duration {
	return time.Duration(float64(median) * math.Exp(sigma*h.rng.NormFloat64()))
}

func clamp(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, v)) }

// aim picks the point inside a w x h target centred on (cx, cy) that a person would land on: near
// the centre, rarely on it exactly, and well inside the edges.
func (h *Human) aim(cx, cy, w, hgt float64) Point {
	return Point{
		X: cx + clamp(h.rng.NormFloat64()*w/10, -w/4, w/4),
		Y: cy + clamp(h.rng.NormFloat64()*hgt/10, -hgt/4, hgt/4),
	}
}

// path is the pointer's positions, one per frame, from the current position to to, ending exactly
// on to. A target of width w (0: unknown) is reached in the time Fitts's law gives for its
// distance and size, along a cubic Bezier bowed to one side, with minimum-jerk easing (slow start,
// fast middle, slow arrival). A long move sometimes overshoots and comes back. When the pointer's
// position is not known it starts a few hundred pixels away.
func (h *Human) path(to Point, w float64) []Point {
	from := h.cursor
	if !h.known {
		a := h.rng.Float64() * 2 * math.Pi
		r := 150 + h.rng.Float64()*300
		from = Point{X: math.Max(0, to.X+r*math.Cos(a)), Y: math.Max(0, to.Y+r*math.Sin(a))}
	}
	dx, dy := to.X-from.X, to.Y-from.Y
	d := math.Hypot(dx, dy)
	if d < 2 {
		return []Point{to}
	}
	if w < 8 {
		w = 8
	}
	if d > 250 && h.rng.Float64() < 0.5 {
		ux, uy := dx/d, dy/d
		over := d * (0.03 + 0.04*h.rng.Float64())
		mid := Point{X: to.X + ux*over - uy*h.rng.NormFloat64()*4, Y: to.Y + uy*over + ux*h.rng.NormFloat64()*4}
		first := h.segment(from, mid, w)
		return append(first, h.segment(mid, to, w*3)...)
	}
	return h.segment(from, to, w)
}

// segment is one eased, bowed stroke from a to b (excluding a, ending on b).
func (h *Human) segment(a, b Point, w float64) []Point {
	dx, dy := b.X-a.X, b.Y-a.Y
	d := math.Hypot(dx, dy)
	if d < 1 {
		return []Point{b}
	}
	secs := (0.12 + 0.14*math.Log2(d/w+1)) * math.Exp(0.15*h.rng.NormFloat64())
	secs = clamp(secs, 0.1, 1.4)
	n := int(math.Ceil(secs / frame.Seconds()))
	// Control points a third and two thirds of the way along, pushed off the straight line to one
	// side, so the stroke bows the way a wrist's arc does.
	nx, ny := -dy/d, dx/d
	k1 := clamp(h.rng.NormFloat64()*0.12, -0.3, 0.3) * d
	k2 := clamp(k1/d*0.6+h.rng.NormFloat64()*0.05, -0.3, 0.3) * d
	c1 := Point{X: a.X + dx*0.3 + nx*k1, Y: a.Y + dy*0.3 + ny*k1}
	c2 := Point{X: a.X + dx*0.7 + nx*k2, Y: a.Y + dy*0.7 + ny*k2}
	pts := make([]Point, 0, n)
	for i := 1; i <= n; i++ {
		t := float64(i) / float64(n)
		s := t * t * t * (10 - 15*t + 6*t*t) // minimum jerk
		u := 1 - s
		p := Point{
			X: u*u*u*a.X + 3*u*u*s*c1.X + 3*u*s*s*c2.X + s*s*s*b.X,
			Y: u*u*u*a.Y + 3*u*u*s*c1.Y + 3*u*s*s*c2.Y + s*s*s*b.Y,
		}
		if i < n {
			p.X += h.rng.NormFloat64() * 0.4
			p.Y += h.rng.NormFloat64() * 0.4
		}
		pts = append(pts, p)
	}
	pts[len(pts)-1] = b
	return pts
}

// moveTo travels the pointer to a point inside the target (p is its centre, p.W x p.H its size) and
// returns the point it ended on. The point is off the centre only for a target found by id in the
// top document, and only when the target is what is top-most there (the locate checked only the
// centre); otherwise it is the centre the locate verified.
func (h *Human) moveTo(ctx context.Context, conn *CDPConn, p mousePoint) (mousePoint, error) {
	dst := Point{X: float64(p.X), Y: float64(p.Y)}
	if p.W > 0 && p.H > 0 && p.id != "" {
		if a := h.aim(dst.X, dst.Y, float64(p.W), float64(p.H)); h.aimOK(ctx, conn, p.id, a) {
			dst = a
		}
	}
	var end mousePoint
	tick := h.ticker()
	for _, pt := range h.path(dst, float64(p.W)) {
		end = p.at(int(math.Round(pt.X)), int(math.Round(pt.Y)))
		if err := end.send(ctx, conn, map[string]interface{}{"type": "mouseMoved", "button": "none", "clickCount": 0}); err != nil {
			return end, err
		}
		h.cursor, h.known = Point{X: float64(end.X), Y: float64(end.Y)}, true
		h.emit("move", 0)
		if err := tick(ctx); err != nil {
			return end, err
		}
	}
	return end, nil
}

// aimOK says whether the pointer may land at a for the target id (__smAimOK).
func (h *Human) aimOK(ctx context.Context, conn *CDPConn, id string, a Point) bool {
	raw, err := EvalJSON(ctx, conn, actionsJS+fmt.Sprintf("\n__smAimOK(%s, %d, %d)",
		idSelectorJSON(id), int(math.Round(a.X)), int(math.Round(a.Y))))
	if err != nil {
		return false
	}
	var ok bool
	return json.Unmarshal(raw, &ok) == nil && ok
}

// click travels to the target, settles for a moment, and presses and holds the button the way a
// finger does.
func (h *Human) click(ctx context.Context, conn *CDPConn, p mousePoint) (mousePoint, error) {
	// Note the control the click is meant for before the pointer's arrival can change it (a
	// hover-revealed button). Only for a target found by id in the top document.
	check := p.id != ""
	if check {
		if _, err := EvalJSON(ctx, conn, actionsJS+fmt.Sprintf("\n__smAimMark(%d, %d)", p.X, p.Y)); err != nil {
			check = false
		}
	}
	end, err := h.moveTo(ctx, conn, p)
	if err != nil {
		return end, fmt.Errorf("click: %w", err)
	}
	if err := h.sleep(ctx, h.lognormal(90*time.Millisecond, 0.4)); err != nil {
		return end, err
	}
	if check {
		if end, err = h.reaim(ctx, conn, p, end); err != nil {
			return end, err
		}
	}
	if err := end.send(ctx, conn, map[string]interface{}{"type": "mousePressed", "button": "left", "clickCount": 1}); err != nil {
		return end, fmt.Errorf("click: %w", err)
	}
	h.emit("down", 0)
	release := func(ctx context.Context) error {
		defer h.emit("up", 0)
		return end.send(ctx, conn, map[string]interface{}{"type": "mouseReleased", "button": "left", "clickCount": 1})
	}
	if err := h.sleep(ctx, h.lognormal(85*time.Millisecond, 0.3)); err != nil {
		// Canceled with the button down: let go anyway, so the browser is not left mid-press (a
		// drag in the making) for the next command.
		cleanup, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = release(cleanup)
		return end, err
	}
	if err := release(ctx); err != nil {
		return end, fmt.Errorf("click: %w", err)
	}
	return end, nil
}

// reaim checks, on arrival at end, that the control under the pointer is still the one the click
// was aimed at, and when something else has appeared there moves on to a point of the target where
// it is not. When no such point is visible it clicks where it is, as the plain click would.
func (h *Human) reaim(ctx context.Context, conn *CDPConn, p, end mousePoint) (mousePoint, error) {
	raw, err := EvalJSON(ctx, conn, actionsJS+fmt.Sprintf("\n__smAimCheck(%s, %d, %d)", idSelectorJSON(p.id), end.X, end.Y))
	if err != nil {
		return end, nil
	}
	var r struct {
		OK   bool `json:"ok"`
		None bool `json:"none"`
		X, Y int
	}
	if json.Unmarshal(raw, &r) != nil || r.OK || r.None {
		return end, nil
	}
	to := p.at(r.X, r.Y)
	to.W, to.H = 0, 0 // land on the point found, not near it
	end, err = h.moveTo(ctx, conn, to)
	if err != nil {
		return end, err
	}
	return end, h.sleep(ctx, h.lognormal(120*time.Millisecond, 0.4))
}

// scrollToward brings an element of the top document that is not wholly visible to the middle of
// the window in a few eased flicks, as a wheel or trackpad does, so the locate that follows finds
// it visible and does not jump. An element in a frame, or one inside its own scrolling container,
// is left to the locate's instant scroll.
func (h *Human) scrollToward(ctx context.Context, conn *CDPConn, id string) {
	raw, f, err := evalForID(ctx, conn, id, actionsJS+fmt.Sprintf("\n__smHumanScrollDelta(%s)", idSelectorJSON(id)))
	if err != nil || f != nil {
		return
	}
	var delta float64
	if json.Unmarshal(raw, &delta) != nil || math.Abs(delta) < 1 {
		return
	}
	_ = h.scrollBy(ctx, conn, delta)
}

// scrollBy scrolls the window by delta pixels in flicks of a few hundred pixels, each eased out
// over a quarter to half a second, with short pauses between them. It scrolls with
// window.scrollBy, as ScrollBy does (wheel events race renderer teardown).
func (h *Human) scrollBy(ctx context.Context, conn *CDPConn, delta float64) error {
	sign := 1.0
	if delta < 0 {
		sign = -1
	}
	left := math.Abs(delta)
	for left >= 1 {
		flick := math.Min(left, 350+h.rng.Float64()*550)
		left -= flick
		n := int(math.Ceil((0.25 + 0.2*h.rng.Float64()) / frame.Seconds()))
		done := 0.0
		tick := h.ticker()
		for i := 1; i <= n; i++ {
			t := float64(i) / float64(n)
			at := flick * (1 - math.Pow(1-t, 3)) // ease out
			step := math.Round(at - done)
			done += step
			if step != 0 {
				// behavior "instant": a page with scroll-behavior: smooth would otherwise animate every
				// frame's step on its own, and the target would still be moving when it is measured.
				if _, err := EvalJSON(ctx, conn, fmt.Sprintf("window.scrollBy({top: %d, behavior: 'instant'})", int(sign*step))); err != nil {
					return err
				}
				h.emit("scroll", sign*step)
			}
			if err := tick(ctx); err != nil {
				return err
			}
		}
		if left >= 1 {
			if err := h.sleep(ctx, h.lognormal(140*time.Millisecond, 0.4)); err != nil {
				return err
			}
		}
	}
	// Let the page's scroll handlers and lazy content catch up before the target is measured.
	return h.sleep(ctx, h.lognormal(200*time.Millisecond, 0.3))
}

// ticker returns a function that waits for the next frame boundary, counted from when the ticker
// was made, so the time each CDP call takes comes out of the frame instead of stretching it.
func (h *Human) ticker() func(ctx context.Context) error {
	next := time.Now()
	return func(ctx context.Context) error {
		next = next.Add(frame)
		return h.sleep(ctx, time.Until(next))
	}
}

// keyHold is how long a key stays down.
func (h *Human) keyHold() time.Duration { return h.lognormal(70*time.Millisecond, 0.3) }

// keyGap is the pause before typing r after prev: a typist's rhythm, slower after a space or
// punctuation, and now and then a longer hesitation.
func (h *Human) keyGap(prev rune) time.Duration {
	d := h.lognormal(110*time.Millisecond, 0.35)
	if unicode.IsSpace(prev) || unicode.IsPunct(prev) {
		d += h.lognormal(120*time.Millisecond, 0.5)
	}
	if h.rng.Float64() < 0.04 {
		d += h.lognormal(500*time.Millisecond, 0.5)
	}
	return d
}
