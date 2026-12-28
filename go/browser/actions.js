// Live-DOM action helpers used by actions.go. Depends on
// __smDeepQuery/__smDeepQueryAll from deepquery.js being prepended.

function __smBoundsBySelector(sel) {
  const el = __smDeepQuery(document, sel);
  if (!el) return null;
  const r = el.getBoundingClientRect();
  return {
    x: Math.round(r.left),
    y: Math.round(r.top),
    width: Math.round(r.width),
    height: Math.round(r.height),
  };
}

// __smFullyVisible reports whether el's box lies inside the viewport and inside
// the visible area of every ancestor that clips its overflow (a scrolling
// column, a modal body). The viewport alone is not enough: a card scrolled
// under its column's header is inside the viewport and still cannot be reached.
function __smFullyVisible(el) {
  const r = el.getBoundingClientRect();
  let left = 0,
    top = 0,
    right = window.innerWidth,
    bottom = window.innerHeight;
  const clips = /auto|scroll|hidden|clip|overlay/;
  for (let p = el.parentElement; p; p = p.parentElement) {
    const cs = getComputedStyle(p);
    const clipX = clips.test(cs.overflowX),
      clipY = clips.test(cs.overflowY);
    if (!clipX && !clipY) continue;
    const pr = p.getBoundingClientRect();
    if (clipX) {
      left = Math.max(left, pr.left);
      right = Math.min(right, pr.right);
    }
    if (clipY) {
      top = Math.max(top, pr.top);
      bottom = Math.min(bottom, pr.bottom);
    }
  }
  return (
    r.width > 0 &&
    r.height > 0 &&
    r.left >= left &&
    r.top >= top &&
    r.right <= right &&
    r.bottom <= bottom
  );
}

// __smDragPrepare picks the point a drag starts from, in viewport coordinates,
// and returns the viewport size. The element is
// scrolled to the center of the viewport only when it is not already fully
// visible: scrolling a visible element moves the layout the caller measured the
// drop target in (an inner list scrolls under its header and the target's top
// ends up clipped). force scrolls it regardless: for an element in a frame,
// "fully visible" is judged in the frame's own viewport, and the frame itself
// can still be off the top page's screen.
//
// With an offset (offX/offY, from the element's top-left corner) that is the
// point; hit says whether the element is what is top-most there. Without one it
// is the first point of a coarse grid over the element whose top-most element
// is the element itself or a descendant that is not interactive (a chip, a
// button, a link, an input), because pressing those starts a click or a focus,
// not a drag. It falls back to the center. Returns null when the element is
// gone.
function __smDragPrepare(sel, offX, offY, force) {
  const el = __smDeepQuery(document, sel);
  if (!el) return null;
  if (force || !__smFullyVisible(el)) {
    el.scrollIntoView({
      block: "center",
      inline: "center",
      behavior: "instant",
    });
  }
  const r = el.getBoundingClientRect();
  const view = { width: window.innerWidth, height: window.innerHeight };
  const onScreen = (x, y) =>
    x >= 0 && y >= 0 && x < view.width && y < view.height;
  const inside = (x, y) => {
    if (!onScreen(x, y)) return false;
    const at = document.elementFromPoint(x, y);
    return !!at && (at === el || el.contains(at));
  };
  if (offX != null && offY != null) {
    const x = Math.round(r.left) + offX,
      y = Math.round(r.top) + offY;
    return { view, x, y, hit: inside(x, y) };
  }
  const interactive =
    'button,a[href],input,select,textarea,label,summary,[role=button],[role=link],[role=checkbox],[role=menuitem],[role=switch],[contenteditable=""],[contenteditable=true]';
  const fracs = [0.5, 0.15, 0.85, 0.3, 0.7];
  for (const fy of fracs) {
    for (const fx of fracs) {
      const x = Math.floor(r.left + r.width * fx);
      const y = Math.floor(r.top + r.height * fy);
      if (!inside(x, y)) continue;
      const hot = document.elementFromPoint(x, y).closest(interactive);
      if (hot && hot !== el && el.contains(hot)) continue;
      return { view, x, y, hit: true };
    }
  }
  const x = Math.floor(r.left + r.width / 2),
    y = Math.floor(r.top + r.height / 2);
  return { view, x, y, hit: inside(x, y) };
}

// __smDropCheck says whether the viewport point (x, y) is on screen and is
// over el, the drop target (the element or one of its descendants is top-most
// there). A point inside the target's box can still be clipped by a scrolling
// ancestor or covered by a sticky header; elementFromPoint sees both. covered
// names what is there instead.
function __smDropCheck(sel, x, y) {
  const inViewport =
    x >= 0 && y >= 0 && x < window.innerWidth && y < window.innerHeight;
  if (!inViewport) return { hit: false, covered: "" };
  const el = __smDeepQuery(document, sel);
  const at = document.elementFromPoint(x, y);
  const hit = !!el && !!at && (at === el || el.contains(at));
  let covered = "";
  if (!hit && at) {
    covered = at.tagName.toLowerCase();
    const comp = at.closest("[data-component]");
    if (comp)
      covered += "[data-component=" + comp.getAttribute("data-component") + "]";
    else if (at.id) covered += "#" + at.id;
  }
  return { hit, covered };
}

// __smLocateForClick scrolls the element to the center of the viewport and
// reports whether its center is actually the top-most element there (so a
// target hidden behind an overlay is reported as not-hit rather than clicked
// through).
//
// A target wholly visible (inside the viewport and every clipping ancestor,
// __smFullyVisible) and not covered at its center (a hit test) is not scrolled
// at all. One that something covers is scrolled, since a fixed or sticky header
// can sit over an element that is inside the viewport; if no scroll uncovers it,
// the hit test below reports it as covered. One that is scrolled is brought into view horizontally only as far as needed
// ("nearest"), never centered:
// centering scrolls every scrollable ancestor, including an overflow:hidden
// one that is wider than its box only because a tooltip overflows it. That
// moves the content under a still mouse, which closes the tooltip, which
// snaps the scroll back, and the click lands where the target was a moment
// before (on its neighbour).
// force scrolls even a visible target: an element visible in its own frame can
// sit in a frame that is itself off the top page's screen, and only a scroll
// started from the element (which scrolls the enclosing documents too) brings
// it into view. The caller asks for it after measuring the frame's position.
function __smLocateForClick(sel, force) {
  const el = __smDeepQuery(document, sel);
  if (!el) return { found: false };
  return __smLocateElement(el, force);
}

// __smScrollSnapshot records the scroll position of the window and of every
// scrolling ancestor of el, for __smScrollRestore. The walk is the one
// scrollIntoView takes: a slotted node's parent is the slot it is assigned to
// (which can sit inside a scrolling box in the host's shadow tree), and a
// shadow root's is its host. A scrolling box inside a closed shadow root cannot
// be reached from page script (assignedSlot answers null for a slot in one), so
// a target slotted into such a box is the exception to the "page left where it
// was" guarantee: its box stays at the last alignment tried.
function __smScrollSnapshot(el) {
  const boxes = [];
  const up = (n) =>
    n.assignedSlot ||
    n.parentNode ||
    (typeof ShadowRoot !== "undefined" && n instanceof ShadowRoot
      ? n.host
      : null);
  for (let n = up(el); n; n = up(n)) {
    if (
      n instanceof Element &&
      (n.scrollHeight > n.clientHeight || n.scrollWidth > n.clientWidth)
    ) {
      boxes.push({ n, left: n.scrollLeft, top: n.scrollTop });
    }
  }
  return { x: window.scrollX, y: window.scrollY, boxes };
}

// __smScrollRestore puts back what __smScrollSnapshot recorded, touching only
// the positions that have moved. It scrolls instantly: assigning scrollTop
// follows the scroller's CSS scroll-behavior, and a smooth one would still be
// on its way back when the caller measures again.
function __smScrollRestore(saved) {
  for (const b of saved.boxes) {
    if (b.n.scrollLeft === b.left && b.n.scrollTop === b.top) continue;
    if (typeof b.n.scrollTo === "function") {
      b.n.scrollTo({ left: b.left, top: b.top, behavior: "instant" });
    } else {
      b.n.scrollLeft = b.left;
      b.n.scrollTop = b.top;
    }
  }
  if (window.scrollX !== saved.x || window.scrollY !== saved.y) {
    window.scrollTo({ left: saved.x, top: saved.y, behavior: "instant" });
  }
}

function __smLocateElement(el, force) {
  const hits = (r) => {
    const x = Math.floor(r.left + r.width / 2),
      y = Math.floor(r.top + r.height / 2);
    // For a point inside a shadow tree elementFromPoint answers the shadow host,
    // and contains() does not cross the boundary: descend to the element that is
    // really there, so an unobstructed target in an open shadow root is not
    // taken for a covered one. A real overlay is still a different element.
    let at = document.elementFromPoint(x, y);
    while (at && at.shadowRoot && at !== el) {
      const inner = at.shadowRoot.elementFromPoint(x, y);
      if (!inner || inner === at) break;
      at = inner;
    }
    return !!at && (at === el || el.contains(at) || at.contains(el));
  };
  let r = el.getBoundingClientRect();
  // Inside the viewport is not the same as reachable: a fixed or sticky header
  // (or footer) can sit over an element that is fully inside the viewport and
  // its clip ancestors. So the test is also a hit test at the click point, and
  // an element something else is drawn over is scrolled too. Centering it
  // clears a bar on one edge; if that is not enough (bars on both edges, a tall
  // element), try each edge in turn, at most three scrolls in all. An element
  // that no scroll uncovers (an overlay, a modal) stays reported as covered.
  // When the target was fully visible to begin with, the scrolls that found
  // nothing are undone, so the failed click leaves the page where it was (as it
  // did before the retries existed); any other target is left centered.
  const wasVisible = __smFullyVisible(el);
  if (force || !wasVisible || !hits(r)) {
    const saved = wasVisible && !force ? __smScrollSnapshot(el) : null;
    let found = false;
    for (const block of ["center", "end", "start"]) {
      el.scrollIntoView({ block, inline: "nearest", behavior: "instant" });
      r = el.getBoundingClientRect();
      if ((found = hits(r))) break;
    }
    if (!found) {
      if (saved) __smScrollRestore(saved);
      else
        el.scrollIntoView({
          block: "center",
          inline: "nearest",
          behavior: "instant",
        });
      r = el.getBoundingClientRect();
    }
  }
  const cx = Math.floor(r.left + r.width / 2),
    cy = Math.floor(r.top + r.height / 2);
  const inViewport =
    r.width > 0 &&
    r.height > 0 &&
    cx >= 0 &&
    cy >= 0 &&
    cx < window.innerWidth &&
    cy < window.innerHeight;
  const hit = inViewport && hits(r);
  return {
    found: true,
    inViewport,
    hit,
    cx,
    cy,
    w: Math.floor(r.width),
    h: Math.floor(r.height),
  };
}

// A human-like click (Human) arrives slowly, and arriving can change what is
// under the pointer: a card that shows a quick-add button on hover puts it right
// where the pointer was heading. Before the pointer sets off, __smAimMark notes
// the control (the nearest interactive element) at the point it is aiming for; on
// arrival __smAimCheck says whether that is still the control under the pointer,
// and if not, finds another point of the target where it is. A person does the
// same when a button pops up under their cursor. The note is a WeakRef in a page
// global, not an attribute, so it never shows up in the page's DOM. (Only
// function declarations at the top level: this file is evaluated again with
// every action, and a second top-level const would be a redeclaration error.)
function __smControlAt(x, y) {
  const at = document.elementFromPoint(x, y);
  return at
    ? at.closest(
        "button,a[href],input,select,textarea,label,summary,[role=button],[role=link],[role=checkbox],[role=menuitem],[role=switch],[role=tab],[role=option]",
      )
    : null;
}

// __smAimOK says whether a human-like pointer may land at (x, y) for the target
// sel: the point is on screen and the element top-most there is the target or
// inside it. The locate hit-tests only the target's center; a point jittered off
// the center can fall on an overlay, outside a clipping ancestor, or off screen
// for a target that is only partly visible.
function __smAimOK(sel, x, y) {
  if (x < 0 || y < 0 || x >= window.innerWidth || y >= window.innerHeight)
    return false;
  const el = __smDeepQuery(document, sel);
  const at = document.elementFromPoint(x, y);
  return !!el && !!at && (at === el || el.contains(at));
}

function __smAimMark(x, y) {
  const c = __smControlAt(x, y);
  window.__smAim = c ? new WeakRef(c) : null;
  return !!c;
}

function __smAimCheck(sel, x, y) {
  const want = window.__smAim ? window.__smAim.deref() : null;
  window.__smAim = null;
  if (!want || !want.isConnected || __smControlAt(x, y) === want) {
    return { ok: true };
  }
  const el = __smDeepQuery(document, sel);
  if (!el) return { ok: true };
  const r = el.getBoundingClientRect();
  const fracs = [0.5, 0.35, 0.65, 0.2, 0.8, 0.1, 0.9];
  for (const fy of fracs) {
    for (const fx of fracs) {
      const px = Math.floor(r.left + r.width * fx),
        py = Math.floor(r.top + r.height * fy);
      if (
        px < 0 ||
        py < 0 ||
        px >= window.innerWidth ||
        py >= window.innerHeight
      )
        continue;
      if (__smControlAt(px, py) === want) return { ok: false, x: px, y: py };
    }
  }
  return { ok: false, none: true };
}

// __smHumanScrollDelta is how far the window has to scroll to bring el to the
// middle of the viewport, for a human-like (eased, multi-step) scroll before the
// locate: 0 when el is already wholly visible (the locate would not scroll it
// either) or missing, and clamped to what the window can scroll. It is also 0
// for an element inside a scrollable container of its own: scrolling the window
// would not bring it into view, and the locate scrolls the container.
function __smHumanScrollDelta(sel) {
  const el = __smDeepQuery(document, sel);
  if (!el || __smFullyVisible(el)) return 0;
  for (let p = el.parentElement; p; p = p.parentElement) {
    if (p === document.body || p === document.documentElement) break;
    if (
      /auto|scroll|overlay/.test(getComputedStyle(p).overflowY) &&
      p.scrollHeight > p.clientHeight
    ) {
      return 0;
    }
  }
  const r = el.getBoundingClientRect();
  const se = document.scrollingElement || document.documentElement;
  const max = se.scrollHeight - window.innerHeight - window.scrollY;
  const want = r.top + r.height / 2 - window.innerHeight / 2;
  return Math.round(Math.max(-window.scrollY, Math.min(max, want)));
}

// __smComposedContains says whether el is t or inside it, crossing shadow
// boundaries (contains() does not): a button in a web component's shadow root
// is inside the drawer that holds the component.
function __smComposedContains(t, el) {
  for (let n = el; n;) {
    if (n === t) return true;
    n = n.parentNode || (n instanceof ShadowRoot ? n.host : null);
  }
  return false;
}

// __smMoving says whether a finite CSS transition or animation (or a Web
// Animation) is running on el or on an element that contains it, across shadow
// boundaries: what moves a box without a DOM change. Infinite ones (a spinner)
// never end, so they are not waited for.
function __smMoving(el) {
  if (typeof document.getAnimations !== "function") return false;
  return document.getAnimations().some((a) => {
    if (a.playState !== "running" || !a.effect) return false;
    const t = a.effect.target;
    if (!t || !__smComposedContains(t, el)) return false;
    const end = a.effect.getComputedTiming
      ? a.effect.getComputedTiming().endTime
      : 0;
    return end !== Infinity;
  });
}

// __smAwaitStill resolves once el has stopped moving: no finite animation runs
// on it or its ancestors (__smMoving) and its box is the same on two reads a
// frame's time apart. It gives up after maxMs. A pointer action then measures
// where the element comes to rest rather than a frame of its entrance: a drawer
// that slides in reads as visible on its first frame (opacity and display are
// already final) while its box is still off to the side, and a click measured
// there reports the target outside the viewport. The animation check is needed
// as well as the box check because a transition starts moving only a frame
// after it is triggered, so the first two reads can agree. Reads are paced by a
// timer, not requestAnimationFrame, which Chrome throttles in a frame that is
// off screen (an element there would wait out maxMs for nothing).
//
// It holds the element, not a selector: a data-sightmap-id is minted per
// extraction in document order, so another extraction during the wait can put
// the same id on a different node. Resolves with whether el settled (false:
// detached, or still moving at maxMs).
function __smAwaitStill(el, maxMs) {
  const frame = (fn) => setTimeout(fn, 16);
  const box = () => {
    const r = el.getBoundingClientRect();
    return r.left + "," + r.top + "," + r.width + "," + r.height;
  };
  return new Promise((resolve) => {
    let done = false;
    const finish = (still) => {
      if (done) return;
      done = true;
      clearTimeout(timer);
      resolve(still);
    };
    // The bound, as its own timer: a background tab's timers are slowed to
    // one a second, and the answer must still come at maxMs.
    const timer = setTimeout(() => finish(false), maxMs);
    if (!el || !el.isConnected) return finish(false);
    let last = box();
    const tick = () => {
      if (done) return;
      if (!el.isConnected) return finish(false);
      const now = box();
      if (now === last && !__smMoving(el)) return finish(true);
      last = now;
      frame(tick);
    };
    frame(tick);
  });
}

// __smLocateWhenStill is __smLocateForClick on the element sel matches now,
// once it has stopped moving (__smAwaitStill, up to maxMs): the element is
// looked up once, so the one waited for is the one measured.
async function __smLocateWhenStill(sel, force, maxMs) {
  const el = __smDeepQuery(document, sel);
  if (!el) return { found: false };
  await __smAwaitStill(el, maxMs);
  if (!el.isConnected) return { found: false };
  return __smLocateElement(el, force);
}

function __smClickBySelector(sel) {
  __smDeepQuery(document, sel)?.click();
}

function __smReadValueBySelector(sel) {
  const el = __smDeepQuery(document, sel);
  if (!el || el.value == null) return null;
  return String(el.value);
}

// __smScrollIntoViewBySelector is wrapped in try/catch so a syntactically
// invalid selector (e.g. a bare numeric probe ID) degrades silently rather
// than surfacing as an EvalJSON JS exception.
function __smScrollIntoViewBySelector(sel) {
  try {
    const el = __smDeepQuery(document, sel);
    if (el) el.scrollIntoView({ block: "center", behavior: "instant" });
  } catch (_) {}
}

// __smFocusBySelector gives the element keyboard focus, for a keypress that
// should land on it without a click. It reports "focused" when the element is
// its own document's or shadow root's active element afterwards, "not-focused"
// when focus() did nothing (no tabindex, disabled, hidden) and "missing" when
// no element matches.
function __smFocusBySelector(sel) {
  const el = __smDeepQuery(document, sel);
  if (!el) return "missing";
  el.scrollIntoView({ block: "center", inline: "center", behavior: "instant" });
  if (typeof el.focus === "function") el.focus();
  const root = el.getRootNode();
  return root && root.activeElement === el ? "focused" : "not-focused";
}

// __smBlurDeep blurs el, or the element deep inside its open shadow roots that
// holds the focus when el is only the host the document reports, and reports
// whether anything was blurred. The body is also what document.activeElement
// answers when nothing is focused, and blurring it then does nothing, so for
// the body and the root element the answer is whether a blur event fired: it
// does when the page explicitly focused one (a tabindex on it), not otherwise.
function __smBlurDeep(el) {
  while (el.shadowRoot && el.shadowRoot.activeElement) {
    el = el.shadowRoot.activeElement;
  }
  if (typeof el.blur !== "function") return false;
  const doc = el.ownerDocument;
  if (el !== doc.body && el !== doc.documentElement) {
    el.blur();
    return true;
  }
  let fired = false;
  const onBlur = () => {
    fired = true;
  };
  el.addEventListener("blur", onBlur);
  el.blur();
  el.removeEventListener("blur", onBlur);
  return fired;
}

// __smBlurBySelector moves focus off the element, but only when it is the
// focused element of its own document or shadow root: it reports "blurred",
// "not-focused" (and does nothing) or "missing".
function __smBlurBySelector(sel) {
  const el = __smDeepQuery(document, sel);
  if (!el) return "missing";
  const root = el.getRootNode();
  if (!root || root.activeElement !== el) return "not-focused";
  return __smBlurDeep(el) ? "blurred" : "not-focused";
}

// __smBlurActive blurs whatever element of this document is focused, and
// reports whether there was one (the body holds focus otherwise).
function __smBlurActive() {
  const el = document.activeElement;
  return el ? __smBlurDeep(el) : false;
}

function __smSelectorExists(sel) {
  return !!__smDeepQuery(document, sel);
}

function __smLocationProtocol() {
  return location.protocol;
}

function __smScrollPosition() {
  return { x: window.scrollX, y: window.scrollY };
}

function __smScrollToY(y) {
  window.scrollTo(0, Math.max(0, y - Math.floor(window.innerHeight / 2)));
}

function __smScrollBy(deltaX, deltaY) {
  window.scrollBy(deltaX, deltaY);
}

// __smActiveElement is the focused element, looking through open shadow roots.
function __smActiveElement() {
  let el = document.activeElement;
  while (el && el.shadowRoot && el.shadowRoot.activeElement) {
    el = el.shadowRoot.activeElement;
  }
  return el;
}

// __smSelectActive selects all the content of the focused input, textarea or
// contenteditable, so the next typed text replaces it. It returns whether it
// could, and the content as it was, for the caller to compare with afterwards.
// Doing it through the DOM works on every platform; a Ctrl+A key event does not
// select on macOS Chrome unless the editing command is sent with it.
function __smSelectActive() {
  const el = __smActiveElement();
  if (!el || el === document.body || el === document.documentElement) {
    return { selected: false, value: "" };
  }
  if (typeof el.select === "function" && el.value != null) {
    el.select();
    return { selected: true, value: String(el.value) };
  }
  if (el.isContentEditable) {
    const sel = el.ownerDocument.getSelection();
    const range = el.ownerDocument.createRange();
    range.selectNodeContents(el);
    sel.removeAllRanges();
    sel.addRange(range);
    return { selected: true, value: el.textContent || "" };
  }
  return { selected: false, value: "" };
}

// __smNativeSetValue sets el.value through the setter of the element's own
// prototype (input, textarea or select: HTMLInputElement's setter called on a
// textarea throws "Illegal invocation"), which bypasses the instance-level
// value tracking a framework like React installs (assigning el.value directly
// is swallowed there), then fires the input and change events a user's edit
// would.
function __smNativeSetValue(el, value) {
  const proto = [HTMLInputElement, HTMLTextAreaElement, HTMLSelectElement].find(
    (C) => el instanceof C,
  )?.prototype;
  const setter = proto && Object.getOwnPropertyDescriptor(proto, "value")?.set;
  if (!setter) {
    throw new Error(
      "the focused <" + el.tagName.toLowerCase() + "> has no value to set",
    );
  }
  setter.call(el, value);
  el.dispatchEvent(new Event("input", { bubbles: true }));
  el.dispatchEvent(new Event("change", { bubbles: true }));
}

// __smIsNativeValueType says whether an <input> type is one whose entry
// keystrokes cannot produce: a date, time or month control edits through
// segmented fields that swallow typed characters (typing 2027-04-16 into a date
// holding 2027-04-09 leaves "270416-04-09"), and a color picker or slider has no
// text to type. `fill` sets their value instead of typing it. (A function, not
// a top-level const: this script is evaluated again on every call, in the same
// page, where a second const declaration is a SyntaxError.)
function __smIsNativeValueType(type) {
  return [
    "date",
    "time",
    "datetime-local",
    "month",
    "week",
    "color",
    "range",
  ].includes(type);
}

// __smSetValueIfNative sets the value of the <input> carrying the selector
// natively, when __smIsNativeValueType, and fires input and change.
// It returns {native:false} for anything else (text inputs keep the keystroke
// path). Otherwise it reports the input's type and the value it holds
// afterwards: the browser sanitizes a value it cannot parse (a malformed date)
// to "" and clamps one out of range, so the caller sees what actually took.
// `blocked` is set for a disabled or read-only control a user could not edit.
function __smSetValueIfNative(sel, value) {
  const el = __smDeepQuery(document, sel);
  if (!el || !(el instanceof HTMLInputElement)) return { native: false };
  const type = (el.type || "text").toLowerCase();
  if (!__smIsNativeValueType(type)) return { native: false };
  if (el.disabled || el.readOnly) return { native: true, type, blocked: true };
  __smNativeSetValue(el, value);
  return { native: true, type, blocked: false, value: el.value };
}

// __smFocusProblem says why the focused element cannot be typed into, or is
// null when focus is on a field. `nothing` means focus is on the page itself
// (activeElement is BODY): what a click leaves behind when it never reached the
// page (a hidden tab) or landed on something that cannot take focus.
function __smFocusProblem() {
  const a = __smActiveElement();
  if (!a || a === document.body || a === document.documentElement) {
    return {
      nothing: true,
      reason: `nothing has focus (activeElement is ${a ? a.tagName : "absent"}, visibilityState=${document.visibilityState})`,
    };
  }
  if (!(a instanceof HTMLInputElement || a instanceof HTMLTextAreaElement)) {
    return {
      nothing: false,
      reason: `focus is on <${a.tagName.toLowerCase()}>, not an input or textarea`,
    };
  }
  return null;
}

// __smClearActiveElement empties the focused input, textarea, select or
// contenteditable and returns {ok:true, old} with what it held, or
// {ok:false, reason} when nothing it can clear has focus (so the caller can say
// the field did not take focus, rather than the page's exception). Inputs go
// through __smNativeSetValue, which is what React-controlled fields listen to.
function __smClearActiveElement() {
  const el = __smActiveElement();
  const problem = __smFocusProblem();
  if (
    problem &&
    (problem.nothing ||
      !(el.isContentEditable || el instanceof HTMLSelectElement))
  ) {
    return { ok: false, reason: problem.reason };
  }
  if (el.isContentEditable && el.value == null) {
    const old = el.textContent || "";
    const sel = el.ownerDocument.getSelection();
    const range = el.ownerDocument.createRange();
    range.selectNodeContents(el);
    sel.removeAllRanges();
    sel.addRange(range);
    range.deleteContents();
    el.dispatchEvent(
      new InputEvent("input", { bubbles: true, inputType: "deleteContent" }),
    );
    return { ok: true, old };
  }
  const old = String(el.value);
  __smNativeSetValue(el, "");
  return { ok: true, old };
}

// __smComputedStyles reads the computed value of each named CSS property for
// each element stamped with a data-sightmap-id, in this document: an object of
// id -> {property: value}. An id with no element is left out. A property name
// is the CSS (kebab-case) spelling; custom properties (--x) work too.
function __smComputedStyles(ids, props) {
  const out = {};
  for (const id of ids) {
    const el = __smDeepQuery(
      document,
      `[data-sightmap-id=${JSON.stringify(id)}]`,
    );
    if (!el) continue;
    const cs = getComputedStyle(el);
    const one = {};
    for (const p of props) one[p] = cs.getPropertyValue(p).trim();
    out[id] = one;
  }
  return out;
}
