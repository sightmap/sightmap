---
id: sightmap-c3a8.2
title: Untangle observed runtime types + extraction from the browser package
status: shorn
type: task
priority: 2
created: '2026-08-11T00:24:25Z'
parent: sightmap-c3a8
depends_on:
- sightmap-c3a8.1
tags:
- architecture
---

Highest-risk piece; isolate it. The observed runtime types and the
extraction/normalization logic are entangled with the CDP tool, which forces any
consumer with its own capture (a downstream consumer captures sessions its own way) to import the
`browser` CDP driver just to reuse normalization.

Scope:

- Lift the PURE observed records out of `browser` into the `sightmap` model:
  `Request` (method/url/status/headers/body) and `Message` (level/text/ts). The
  DOM observed type (`comps.ComponentNode`) is already tool-free.
- Split the CDP fetch-handle from the record: `NetworkEntry.conn *CDPConn` +
  `requestID` (lazy body fetch) stay a browser-side concern; the pure record does
  not carry them. Same treatment for any console handle.
- Make `extract` (A11Y-merge + tree rebuild; already "no browser dependency") and
  `probe` (the canonical extractor JS) reusable WITHOUT the CDP driver. `browser`
  keeps its name and becomes purely the CDP tool on top. Don't over-split — the
  goal is model-vs-tool, not more tiny packages.

Direct reuse value: near-identical extraction code exists downstream; this is the
piece they'll consume.

---
Also in this observed-side pass: split the observed element identity out of the
double-duty `SelectorPart`. Introduce `Element` (Tag/Id/Classes/Attrs, no
predicate fields) and move `ComponentNode.Selector *SelectorPart` ->
`ComponentNode.Element *Element` (nil for virtual nodes). Rename the json key
`selector` -> `element` in the same pass and update probe.js + extract (the
observed wire contract). Behavior-neutral. The pattern side is unchanged (SelectorPart/ParsedSelector
names KEPT); it folds into the model in .3.

#### 2026-08-11T13:19:03Z

Slice 1 of .2 DONE (branch refactor/observed-element-identity, commit 4996009,
green): the Element split. `comps.Element{Tag,Id,Classes,Attrs}` introduced;
`ComponentNode.Selector *SelectorPart` (json "selector") -> `Element *Element`
(json "element"). `sel.Matches(el *Element, rule *SelectorPart)`; extract's
`elementFor` projects the parsed compound; render/coverage/browser/cmd read
node.Element; 15 tree fixtures + inline sel-check fixture + component-schema.md
renamed "selector" -> "element". Full go suite + conformance + examples pass,
gofmt clean. Behavior-neutral. `ProbeComponent.Selector` (a string, different
struct) correctly untouched, so probe.js needs no change.

REMAINING in .2 (slice 2, separate commit): untangle the observed network/console
records from the browser CDP tool -- lift pure Request/Message records into the
sightmap model, split NetworkEntry.conn/requestID (lazy body fetch) from the pure
record, make extract/probe reusable without the driver. This is the higher-risk
half; the Element split was landed first as the self-contained, behavior-neutral
opener.

Pushed as PR #190 (branch refactor/observed-element-identity -> main), open for
review. Slice 2 (browser untangle) will STACK atop this branch.

#### 2026-08-11T13:19:03Z

Slice 2 DONE (branch refactor/observed-runtime-records, commit 12a6b8f, green):
observed records lifted out of browser. sightmap.Request + sightmap.Message
(pure, tool-free) added as the observed counterparts of RequestDef/MessageDef.
browser: ConsoleEntry -> sightmap.Message; NetworkEntry -> internal networkRecord
embedding sightmap.Request + the unexported CDP handle (requestID/conn);
Collector.Console/Network return pure records; lazy body fetch keeps the handle.
browser now imports sightmap (acyclic). cmd/sightmap devtools consume the pure
types. Public JSON unchanged (embedded fields promote inline). extract already
had no browser dep, so a consumer can build a tree + records without the CDP
driver -- .2's "extract/probe reusable without the driver" is satisfied by the
record lift (nothing more to move).

Full go suite + conformance + examples pass, gofmt clean. Behavior-neutral.

.2 COMPLETE (both slices). PRs: #190 (Element split) and #191 (records lift,
stacked on #190). Shearing.