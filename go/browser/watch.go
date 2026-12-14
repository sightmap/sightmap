package browser

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

// WatchState is what the in-page change observer reports: its counter, and
// whether this call installed it (a document the observer had not seen).
type WatchState struct {
	// N counts the changes the observer has seen in this document.
	N int64 `json:"n"`
	// Fresh is true when the observer was missing and has just been installed:
	// the document is new (first read, a navigation, a reload), so nothing
	// read from it before is known to still hold.
	Fresh bool `json:"fresh"`
}

// watchScript installs window.__smWatch once per document and returns its
// counter. The counter goes up on:
//
//   - a DOM mutation (subtree, child lists, attributes, text) in the document
//     or any open shadow root, including roots attached later (attachShadow
//     makes no mutation record, so it is hooked, as WaitSettled does);
//   - an event that changes state without a mutation record: an input's .value
//     moves on `input` and `change`, focus on `focus` and `blur`, and `click`,
//     `keydown`, `keyup`, `transitionend`, `animationend`, `popstate` and
//     `hashchange` mark the moments a page tends to change;
//
// and ignores the data-sightmap-* attributes a component extraction stamps on
// the page itself, which would otherwise count every read as a change. Events
// are heard in the capture phase on the window and on each shadow root (a
// `change` event does not cross a shadow boundary).
//
// w.wait(since, heartbeat, quiet, maxChurn) resolves once the counter differs
// from since, then waits for quiet ms without another change (but never past
// maxChurn ms of continuous churn) so one render is one read; or after
// heartbeat ms with no change at all, a safety net for what no mutation or
// event shows (a computed style, say).
const watchScript = `(() => {
  if (window.__smWatch) return { n: window.__smWatch.n, fresh: false };
  const w = window.__smWatch = { n: 0, onbump: null };
  const bump = () => { w.n++; if (w.onbump) w.onbump(); };
  const opts = { subtree: true, childList: true, attributes: true, characterData: true };
  const events = ['input', 'change', 'focus', 'blur', 'click', 'keydown', 'keyup', 'transitionend', 'animationend'];
  const seen = new WeakSet();
  const watch = (root) => {
    if (seen.has(root)) return;
    seen.add(root);
    obs.observe(root, opts);
    if (root !== document) for (const e of events) root.addEventListener(e, bump, true);
    shadowsIn(root);
  };
  const shadowsIn = (node) => {
    const walker = document.createTreeWalker(node, NodeFilter.SHOW_ELEMENT);
    for (let n = walker.currentNode; n; n = walker.nextNode()) if (n.shadowRoot) watch(n.shadowRoot);
  };
  const obs = new MutationObserver((records) => {
    let changed = false;
    for (const r of records) {
      if (r.type === 'attributes' && r.attributeName && r.attributeName.startsWith('data-sightmap-')) continue;
      changed = true;
      for (const n of r.addedNodes) if (n.nodeType === 1) shadowsIn(n);
    }
    if (changed) bump();
  });
  const attach = Element.prototype.attachShadow;
  Element.prototype.attachShadow = function (...a) {
    const root = attach.apply(this, a);
    if (root.mode === 'open') { watch(root); bump(); }
    return root;
  };
  watch(document);
  for (const e of events) window.addEventListener(e, bump, true);
  window.addEventListener('popstate', bump, true);
  window.addEventListener('hashchange', bump, true);
  w.wait = (since, heartbeat, quiet, maxChurn) => new Promise((resolve) => {
    let timer, first = null;
    const finish = (changed) => { clearTimeout(timer); w.onbump = null; resolve({ n: w.n, changed }); };
    const settle = () => {
      const now = performance.now();
      if (first === null) first = now;
      clearTimeout(timer);
      timer = setTimeout(() => finish(true), Math.max(0, Math.min(quiet, first + maxChurn - now)));
    };
    w.onbump = settle;
    if (w.n !== since) settle();
    else timer = setTimeout(() => finish(false), heartbeat);
  });
  return { n: 0, fresh: true };
})()`

// WatchInstall installs the change observer when the document does not have
// it, and reports its counter. Call it before a read and again after: equal
// counters (and no Fresh) mean nothing moved in between.
func WatchInstall(ctx context.Context, conn *CDPConn) (WatchState, error) {
	raw, err := EvalJSON(ctx, conn, watchScript)
	if err != nil {
		return WatchState{}, fmt.Errorf("watch: %w", err)
	}
	var st WatchState
	if err := json.Unmarshal(raw, &st); err != nil {
		return WatchState{}, fmt.Errorf("watch: %w", err)
	}
	return st, nil
}

// WatchWait waits until the page has changed since the counter was since and
// has been quiet for quiet (but not through more than maxChurn of continuous
// churn), or until heartbeat has passed with no change. It returns the counter
// and whether a change was seen. The observer must be installed.
func WatchWait(ctx context.Context, conn *CDPConn, since int64, heartbeat, quiet, maxChurn time.Duration) (int64, bool, error) {
	ctx, cancel := context.WithTimeout(ctx, heartbeat+maxChurn+5*time.Second)
	defer cancel()
	raw, err := EvalJSON(ctx, conn, fmt.Sprintf(`window.__smWatch ? window.__smWatch.wait(%d, %d, %d, %d) : { n: -1, changed: true }`,
		since, heartbeat.Milliseconds(), quiet.Milliseconds(), maxChurn.Milliseconds()))
	if err != nil {
		return 0, false, fmt.Errorf("watch: %w", err)
	}
	var r struct {
		N       int64 `json:"n"`
		Changed bool  `json:"changed"`
	}
	if err := json.Unmarshal(raw, &r); err != nil {
		return 0, false, fmt.Errorf("watch: %w", err)
	}
	return r.N, r.Changed, nil
}
