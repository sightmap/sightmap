const fs = require("fs");
const path = require("path");

(0, eval)(fs.readFileSync(path.join(__dirname, "probe.js"), "utf8"));

describe("state.focused", () => {
  afterEach(() => {
    document.body.innerHTML = "";
  });

  // The probe's state for the element with this id: undefined when the element
  // does not carry `focused`.
  const focusedOf = () => {
    const out = computeCompProps(true, false, "", 0);
    const byId = {};
    for (const r of out.results) {
      if (r.attributes && r.attributes.id)
        byId[r.attributes.id] = r.state.focused;
    }
    return byId;
  };

  test("carried on what can take focus, true only on the active element", () => {
    document.body.innerHTML =
      '<button id="b">x</button><button id="d" disabled>y</button>' +
      '<input id="i"><input id="h" type="hidden"><a id="l" href="#">l</a><a id="n">n</a>' +
      '<div id="t" tabindex="-1"></div><div id="p"></div>';
    document.getElementById("i").focus();
    let f = focusedOf();
    expect(f.i).toBe("true");
    expect(f.b).toBe("false");
    expect(f.d).toBe("false");
    expect(f.l).toBe("false");
    expect(f.t).toBe("false");
    expect(f.h).toBeUndefined();
    expect(f.n).toBeUndefined();
    expect(f.p).toBeUndefined();
    document.getElementById("t").focus();
    f = focusedOf();
    expect(f.t).toBe("true");
    expect(f.i).toBe("false");
  });

  // A shadow host is its own tree's active element while a descendant holds
  // focus, though it could not take focus itself: it carries the state then, and
  // nothing otherwise.
  test("carried on a shadow host that holds a descendant's focus", () => {
    document.body.innerHTML =
      '<div id="host"></div><button id="out">o</button>';
    const root = document.getElementById("host").attachShadow({ mode: "open" });
    root.innerHTML = '<button id="inner">in</button>';
    let f = focusedOf();
    expect(f.host).toBeUndefined();
    expect(f.out).toBe("false");
    root.getElementById("inner").focus();
    f = focusedOf();
    expect(f.host).toBe("true");
    expect(f.inner).toBe("true");
    expect(f.out).toBe("false");
  });

  test("the fallback body carries nothing, an explicitly focused one does", () => {
    document.body.id = "page";
    document.body.innerHTML = '<button id="b">x</button>';
    expect(focusedOf().page).toBeUndefined();
    document.body.setAttribute("tabindex", "-1");
    document.body.focus();
    expect(focusedOf().page).toBe("true");
    document.body.removeAttribute("tabindex");
    document.body.removeAttribute("id");
  });

  test("an input of type=hidden never carries it, even with a tabindex", () => {
    document.body.innerHTML =
      '<input id="h1" type="hidden" tabindex="0"><input id="h2" type="hidden">';
    const f = focusedOf();
    expect(f.h1).toBeUndefined();
    expect(f.h2).toBeUndefined();
  });

  test("an SVG link with only xlink:href carries it", () => {
    document.body.innerHTML =
      '<svg xmlns:xlink="http://www.w3.org/1999/xlink">' +
      '<a id="xl" xlink:href="#x"></a><a id="none"></a></svg>';
    const f = focusedOf();
    expect(f.xl).toBe("false");
    expect(f.none).toBeUndefined();
  });
});

describe("computeCompProps node cap", () => {
  afterEach(() => {
    document.body.innerHTML = "";
  });

  const idNumbers = (out) =>
    out.results.map((r) => parseInt(r.id.slice("2_".length), 10));

  // Every <p> holds a text node, which takes an id of its own. The cap counts
  // those ids too, so a cut document does not run past maxNodes by the text
  // children of the element it was cut at.
  test("a cut document stamps no id past the cap", () => {
    document.body.innerHTML = Array.from(
      { length: 50 },
      (_, i) => `<p>row ${i}</p>`,
    ).join("");
    const out = computeCompProps(true, false, "2_", 10);
    expect(out.success).toBe(true);
    expect(out.truncated).toBe(true);
    expect(Math.max(...idNumbers(out))).toBeLessThanOrEqual(10);
  });

  test("no cap leaves the document whole", () => {
    document.body.innerHTML = "<p>a</p><p>b</p>";
    const out = computeCompProps(true, false, "", 0);
    expect(out.truncated).toBe(false);
  });
});
