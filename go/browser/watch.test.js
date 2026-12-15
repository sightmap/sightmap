const fs = require("fs");
const path = require("path");

const source = fs.readFileSync(path.join(__dirname, "watch.js"), "utf8");
// watch.js is one expression, as Go evaluates it; its completion value is the
// { n, id } it returns.
const install = () => (0, eval)(source);

describe("watch.js", () => {
  const attachShadow = Element.prototype.attachShadow;

  afterEach(() => {
    delete window.__smWatch;
    Element.prototype.attachShadow = attachShadow;
    document.body.innerHTML = "";
  });

  test("installs once and reports the same id and counter after", () => {
    const first = install();
    expect(first.n).toBe(0);
    expect(typeof first.id).toBe("string");
    expect(first.id).not.toBe("");
    expect(install()).toEqual(first);
  });

  test("a new document gets a different id", () => {
    const a = install().id;
    delete window.__smWatch;
    Element.prototype.attachShadow = attachShadow;
    expect(install().id).not.toBe(a);
  });

  test("a click bumps the counter", () => {
    install();
    document.body.dispatchEvent(new Event("click", { bubbles: true }));
    expect(window.__smWatch.n).toBe(1);
  });

  test("a mutation bumps the counter, and a data-sightmap-* attribute does not", async () => {
    install();
    document.body.setAttribute("data-sightmap-id", "7");
    await new Promise((r) => setTimeout(r, 0));
    expect(window.__smWatch.n).toBe(0);
    document.body.appendChild(document.createElement("p"));
    await new Promise((r) => setTimeout(r, 0));
    expect(window.__smWatch.n).toBe(1);
  });

  test("wait reports no change after the heartbeat", async () => {
    install();
    expect(await window.__smWatch.wait(0, 20, 5, 50)).toEqual({
      n: 0,
      changed: false,
    });
  });

  test("two waits at once are both woken by a change", async () => {
    install();
    const a = window.__smWatch.wait(0, 5000, 5, 50);
    const b = window.__smWatch.wait(0, 5000, 5, 50);
    document.body.dispatchEvent(new Event("click", { bubbles: true }));
    expect(await Promise.all([a, b])).toEqual([
      { n: 1, changed: true },
      { n: 1, changed: true },
    ]);
    expect(window.__smWatch.waiters.size).toBe(0);
  });

  test("a wait that ends leaves the other one listening", async () => {
    install();
    const short = window.__smWatch.wait(0, 10, 5, 50);
    const long = window.__smWatch.wait(0, 5000, 5, 50);
    expect(await short).toEqual({ n: 0, changed: false });
    expect(window.__smWatch.waiters.size).toBe(1);
    document.body.dispatchEvent(new Event("click", { bubbles: true }));
    expect(await long).toEqual({ n: 1, changed: true });
  });
});
