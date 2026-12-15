// The in-page change observer behind `browser watch` (watch.go). Evaluated as
// one expression: it installs window.__smWatch once per document and returns
// { n, id }, its counter and its identity.
//
// The identity is what tells one document from another. A page restored from
// the back/forward cache keeps its window, so its observer is still installed
// and nothing is "fresh"; but the observer is the one that was installed when
// the page was first loaded, so its id is not the id of the page shown before.
// A reader compares ids, not whether it had to install.
//
// The counter goes up on:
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
// event shows (a computed style, say). Any number of waits can be pending at
// once (two `watch` processes on one tab); each hears every change and
// removes only itself when it resolves.
(() => {
  if (window.__smWatch)
    return { n: window.__smWatch.n, id: window.__smWatch.id };
  const id = Math.random().toString(36).slice(2) + Date.now().toString(36);
  const w = (window.__smWatch = { n: 0, id, waiters: new Set() });
  const bump = () => {
    w.n++;
    for (const notify of [...w.waiters]) notify();
  };
  const opts = {
    subtree: true,
    childList: true,
    attributes: true,
    characterData: true,
  };
  const events = [
    "input",
    "change",
    "focus",
    "blur",
    "click",
    "keydown",
    "keyup",
    "transitionend",
    "animationend",
  ];
  const seen = new WeakSet();
  const watch = (root) => {
    if (seen.has(root)) return;
    seen.add(root);
    obs.observe(root, opts);
    if (root !== document)
      for (const e of events) root.addEventListener(e, bump, true);
    shadowsIn(root);
  };
  const shadowsIn = (node) => {
    const walker = document.createTreeWalker(node, NodeFilter.SHOW_ELEMENT);
    for (let n = walker.currentNode; n; n = walker.nextNode())
      if (n.shadowRoot) watch(n.shadowRoot);
  };
  const obs = new MutationObserver((records) => {
    let changed = false;
    for (const r of records) {
      if (
        r.type === "attributes" &&
        r.attributeName &&
        r.attributeName.startsWith("data-sightmap-")
      )
        continue;
      changed = true;
      for (const n of r.addedNodes) if (n.nodeType === 1) shadowsIn(n);
    }
    if (changed) bump();
  });
  const attach = Element.prototype.attachShadow;
  Element.prototype.attachShadow = function (...a) {
    const root = attach.apply(this, a);
    if (root.mode === "open") {
      watch(root);
      bump();
    }
    return root;
  };
  watch(document);
  for (const e of events) window.addEventListener(e, bump, true);
  window.addEventListener("popstate", bump, true);
  window.addEventListener("hashchange", bump, true);
  w.wait = (since, heartbeat, quiet, maxChurn) =>
    new Promise((resolve) => {
      let timer,
        first = null;
      const finish = (changed) => {
        clearTimeout(timer);
        w.waiters.delete(settle);
        resolve({ n: w.n, changed });
      };
      const settle = () => {
        const now = performance.now();
        if (first === null) first = now;
        clearTimeout(timer);
        timer = setTimeout(
          () => finish(true),
          Math.max(0, Math.min(quiet, first + maxChurn - now)),
        );
      };
      w.waiters.add(settle);
      if (w.n !== since) settle();
      else timer = setTimeout(() => finish(false), heartbeat);
    });
  return { n: 0, id };
})();
