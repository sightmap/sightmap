package main

import (
	"strings"
	"testing"
)

// Two columns of cards. While a card is dragged a hint shows and the column under
// the pointer highlights; on drop the card moves and both go away.
const dragHoldFixture = `<!doctype html><title>t</title><body style="margin:0;font:14px sans-serif">
<div id="hint" data-component="Hint" style="position:absolute;left:10px;top:200px;display:none">Ordered by priority</div>
<div data-component="Col" id="todo" style="position:absolute;left:10px;top:10px;width:150px;height:150px;background:#eee"></div>
<div data-component="Col" id="done" style="position:absolute;left:200px;top:10px;width:150px;height:150px;background:#eee"></div>
<div data-component="Card" id="card" style="position:absolute;left:30px;top:30px;width:100px;height:40px;background:#9cf;touch-action:none">card</div>
<script>
const card = document.getElementById('card'), hint = document.getElementById('hint');
let drag = null;
card.addEventListener('pointerdown', e => { drag = {x: e.clientX, y: e.clientY}; });
addEventListener('pointermove', e => {
  if (!drag) return;
  if (Math.hypot(e.clientX - drag.x, e.clientY - drag.y) < 4) return;
  hint.style.display = 'block';
  card.style.left = (e.clientX - 50) + 'px'; card.style.top = (e.clientY - 20) + 'px';
  for (const c of document.querySelectorAll('[data-component=Col]')) {
    const r = c.getBoundingClientRect();
    c.dataset.over = String(e.clientX >= r.left && e.clientX < r.right && e.clientY >= r.top && e.clientY < r.bottom);
  }
});
addEventListener('pointerup', e => {
  if (!drag) return;
  drag = null; hint.style.display = 'none';
  for (const c of document.querySelectorAll('[data-component=Col]')) delete c.dataset.over;
  document.body.dataset.dropped = e.clientX + ',' + e.clientY;
});
</script></body>`

func TestDragHoldRealPage(t *testing.T) {
	corpus := `version: 1
views:
  - name: Home
    route: /
    components:
      - {name: Hint, selector: '[data-component="Hint"]'}
      - {name: Card, selector: '[data-component="Card"]'}
      - name: Col
        selector: '[data-component="Col"]'
        properties:
          - {name: over, extract: {from: dom.attr, path: data-over}}
          - {name: col, extract: {from: dom.attr, path: id}}
`
	s := newE2ESession(t, staticSite(dragHoldFixture), corpus)
	ok := func(fn func([]string) error, args ...string) string {
		t.Helper()
		_, stderr, err := s.run(fn, args...)
		if err != nil {
			t.Fatalf("%v: %v\n%s", args, err, stderr)
		}
		return stderr
	}

	// Before: no hint, nothing highlighted.
	ok(runExpect, "Hint", "--prop", "visible=false", "--timeout-ms", "500")

	stderr := ok(runDrag, "Card", "--to", "Col[col=done]", "--hold")
	if !strings.Contains(stderr, "holding Card at") {
		t.Errorf("hold said %q", stderr)
	}
	// Mid-drag, from separate commands (each its own connection): the hint is
	// showing and the column under the pointer is the one highlighted.
	ok(runExpect, "Hint", "--text", "Ordered by priority", "--prop", "visible=true", "--timeout-ms", "2000")
	ok(runExpect, "Col[col=done]", "--prop", "over=true", "--timeout-ms", "2000")
	ok(runExpect, "Col[col=todo]", "--prop", "over=false", "--timeout-ms", "2000")
	// It stays held: a second hold is refused, and the state does not decay.
	if _, _, err := s.run(runDrag, "Card", "--to", "Col[col=todo]", "--hold"); err == nil || !strings.Contains(err.Error(), "already held") {
		t.Errorf("a second --hold = %v", err)
	}
	// So is a plain drag, which would press and release under the held one.
	if _, _, err := s.run(runDrag, "Card", "--to", "Col[col=todo]"); err == nil || !strings.Contains(err.Error(), "a drag is held; release it first") {
		t.Errorf("a plain drag while held = %v", err)
	}
	ok(runExpect, "Hint", "--prop", "visible=true", "--for", "300")

	// Release drops it where it was held, and the mid-drag state ends.
	stderr = ok(runDrag, "--release")
	if !strings.Contains(stderr, "released the drag at") {
		t.Errorf("release said %q", stderr)
	}
	ok(runExpect, "Hint", "--prop", "visible=false", "--timeout-ms", "2000")
	ok(runExpect, "Col[col=done]", "--prop", "over=", "--timeout-ms", "2000")
	if got := s.eval(`document.body.dataset.dropped`); !strings.HasPrefix(got, `"275,`) {
		t.Errorf("dropped at %s, want the centre of the done column (x 275)", got)
	}
	// With nothing held, release says so.
	if _, _, err := s.run(runDrag, "--release"); err == nil || !strings.Contains(err.Error(), "no drag is held") {
		t.Errorf("release with nothing held = %v", err)
	}
	// --release takes nothing else.
	if _, _, err := s.run(runDrag, "--release", "Card"); err == nil {
		t.Error("--release with a source was accepted")
	}

	// With expects between hold and release.
	for _, step := range []struct {
		fn   func([]string) error
		args []string
	}{
		{runDrag, []string{"Card", "--delta-x", "150", "--delta-y", "20", "--hold"}},
		{runExpect, []string{"Hint", "--prop", "visible=true"}},
		{runDrag, []string{"--release"}},
		{runExpect, []string{"Hint", "--prop", "visible=false"}},
	} {
		if _, stderr, err := s.run(step.fn, step.args...); err != nil {
			t.Fatalf("%v: %v\n%s", step.args, err, stderr)
		}
	}
}
