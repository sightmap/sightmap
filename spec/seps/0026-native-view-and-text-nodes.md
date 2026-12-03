---
sep: 0026
title: Type names and Text nodes in native trees
author: Chandler Van De Water (@chandlervdw)
status: Draft
created: 2026-11-02
updated: 2026-12-01
spec-version-target: 1
related-issues: []
related-discussions: []
---

## Summary

Name two things a native component tree MAY carry when the implementation can
see inside the app, and the attributes corpora read from them. A **`type`**
attribute on an element's own node is the name of the app-defined view type
that element stands for (`switch[type="LabeledSwitch"]`). It is carried only
where the tree's source records type names reliably, and a tree without it is
still valid. A **`text`** node stands for one piece of displayed text, with
`field` naming the stored field of its enclosing view that it shows, and
`value` / `format` for a value the app formatted. With these, a corpus reads
title, maker and price from a list row whose accessibility label joins them,
exactly and without patterns. Nothing in the YAML schema changes; a tree that
lacks these attributes and nodes still matches every corpus as it does today.

## Motivation

On iOS, SwiftUI combines the Texts inside a `NavigationLink` or `Button` into
one accessibility element whose label joins them with ", ":

```swift
NavigationLink(value: item.id) {
    CatalogRow(item: item.summary, maker: item.maker)   // HStack { Text(title); Text(maker); Text(price, format: .currency) }
}
.accessibilityIdentifier("catalog-row-\(item.id)")
```

```
button[identifier="catalog-row-1"] "Socks, Wool, Pair of 2, Acme, Inc., $9.99"
```

That is everything an out-of-process accessibility reader gets (the reference
CLI's `sightmap device`, XCUITest, idb). A corpus that wants the title, maker
and price has only one tool, a pattern over `dom.text`:

```yaml
- name: title
  extract: { from: dom.text, pattern: '^(.+?)(?:, [^,]+)?, \$[\d,]+(?:\.\d+)?$' }
```

and that tool cannot work in general. The separator is ", ", values contain
", " (a title "Socks, Wool, Pair of 2", a maker "Acme, Inc."), and no pattern
can tell which comma separates fields. The price is the formatted string, so
a corpus that wants a number has to re-parse a locale-specific currency
format.

An implementation that runs code inside the app (the reference CLI's
`device start --probe`, which reads SwiftUI's view debug graph in the iOS
Simulator) can see each Text with its own string or unformatted value, and the
stored field of the enclosing view that holds it. A source that records data
when the app is built (an SDK or build plugin) can also record the names of the
view types the app defines, which no out-of-process reader sees. The question
this SEP answers is how that data appears in the component tree, so that
corpora written against it mean the same thing in every implementation that
produces it, and degrade cleanly in those that don't.

## Proposal

### Shape

No YAML schema change. The SEP fixes a tree vocabulary that existing
selectors and extract sources already reach.

**Type names.** A tree whose source records type names carries each one as an
attribute on the node of the element it names, not as a node of its own:

```
6 switch[identifier="account.switch.notifications"][type="LabeledSwitch"] "Notifications" (checked)
7 switch[identifier="account.switch.emailReceipts"][type="LabeledSwitch"] "Email receipts" (unchecked)
9 group[type="SegmentedControl"]
    10 button[identifier="account.spice.mild"] "Mild"
```

A corpus selects on it like on any attribute: `[type="LabeledSwitch"]`. The
examples carry no module prefix; the proposal is that the value is the
unqualified name (open question below).

**Where the type name comes from.** A source that records type names may
record them on a wrapper node above the element the view renders, not on the
element itself, and may record the module-qualified name
(`MyApp.LabeledSwitch`). An implementation's projection normalizes both before
the tree reaches a corpus:

- A type wrapper whose only surviving child is an element folds onto that
  element: the element keeps its own role, identifier and text, and gains
  `type`. The wrapper does not appear as a node of its own.
- The module qualifier is removed (`MyApp.LabeledSwitch` becomes
  `LabeledSwitch`).

So a source that reports
`MyApp.LabeledSwitch > [identifier="account.switch.notifications"] > switch`
yields `switch[identifier="account.switch.notifications"][type="LabeledSwitch"]`,
the same node a corpus sees from any other conforming source.

**Text nodes.** The reference CLI's snapshot rendering of a row, with the
`text` nodes added under the element whose label joins them:

```
4 button[identifier="catalog-row-1"] "Socks, Wool, Pair of 2, Acme, Inc., $9.99"
  5 text[field="item.title"] "Socks, Wool, Pair of 2"
  6 text[field="maker"] "Acme, Inc."
  7 text[field="item.price"][format="currency USD"] "9.99" value="9.99"
```

A corpus that reads it:

```yaml
# Before: patterns over the joined label (wrong whenever a value contains ", ")
- name: CatalogRow
  selector: '[identifier^="catalog-row-"]'
  properties:
    - name: title
      extract: { from: dom.text, pattern: '^(.+?), [^,]+, \$[\d.]+$' }

# After
- name: CatalogRow
  selector: '[identifier^="catalog-row-"]'
  properties:
    - name: title
      extract: { from: component, path: Title.text }
    - name: maker
      extract: { from: component, path: Maker.text }
    - name: price
      extract: { from: component, path: Price.value }
  children:
    - name: Title
      selector: 'text[field="item.title"]'
      properties: [{ name: text, extract: { from: dom.text } }]
    - name: Maker
      selector: 'text[field="maker"]'
      properties: [{ name: text, extract: { from: dom.text } }]
    - name: Price
      selector: 'text[field="item.price"]'
      properties: [{ name: value, extract: { from: dom.attr, path: value } }]
```

**JSON Schema diff:** none.

### Semantics

**`type` attribute.** Set on the node of an element that stands for one
instance of a view type the app defines (not one from the platform's UI
framework). Its value is the type's unqualified name without generic
arguments (`LabeledSwitch`, not `MyApp.LabeledSwitch<EmptyView>`; the
module question is open). There is no separate node for the view: the type
rides on the element's own node, so `switch[type="LabeledSwitch"]` is one
selector on one node.

`type` is carried only where the tree's source records type names reliably:
the same element gets the same name on every snapshot of the same screen,
because the source wrote the name down when the app was built (an SDK or build
plugin). A source that has to infer names at run time MUST NOT carry `type`.
For example, SwiftUI's view debug graph inlines app views and names them only
sometimes, and a name that is sometimes missing produces selectors that match
on some screens and not on others. A tree without `type` is still valid, and
a corpus that selects on it MUST still load and match (the selectors match
nothing) in an implementation that does not carry it.

**Status of the reference implementation.** Today's `sightmap device start
--probe` does not produce this form. It emits the `view` node described under
"Alternatives / deferred" below, as an experimental source of type names: the
debug graph names an app view only sometimes, so the node is missing on some
screens, and a selector by type is unreliable there. That is expected to change
when the reference implementation builds its tree from the debug graph.
Corpora should not be written by type yet. The `text` nodes, `field`, `value`
and `format` do not depend on type names and work as described, though
`--probe` currently places the `text` nodes under the `view` node when it
emits one, and directly under the element otherwise.

A type name never implies a role. The element's role comes from the source's
own role vocabulary, and a definition by `type` layers on top of definitions
by `identifier` and does not contradict them.

**`text` node.** Tag and role `text`, as in any tree. Directly under an
element whose label joins several texts:

| Attribute | Value |
|---|---|
| `text` (and the node's name) | The text's own string. For a formatted value, the unformatted value (below). |
| `field` | The stored field of the enclosing app view whose value the text shows, as a dotted path from that view (`maker`, `item.title`), when exactly that value is shown. Absent for computed or literal text. Numbers are in their shortest round-trip decimal form (`9.99`, `12`), booleans `true` / `false`. |
| `value` | For text that displays a value through a formatter (`Text(9.99, format: .currency(code: "USD"))`), the unformatted value. |
| `format` | For such text, a short name of the formatter: `currency <ISO code>`, `number`, `percent`, `date`. |

`field` names a field of a view that is not itself in the tree. It is a hook
for corpora, in the form the app's source spells it, and it does not depend on
the view's type name being known.

**Placement.** An implementation adds these nodes under the existing element
they belong to. It MUST NOT remove or re-parent the elements it would report
without them, and it MUST NOT add a `text` node whose string an existing
element already reports separately (as its own label or a child's), so a tree
never shows the same text twice. Children are ordered by position on screen
(top to bottom, then leading to trailing), not by declaration.

**Privacy.** The stored fields of a view can hold more than the screen shows.
An implementation MUST apply its credential redaction to a `text` node whose
`field` names a token, password, secret or key (any path segment), so the node
carries `<redacted>`. It MUST NOT add nodes under a secure text field.
Component privacy rules (SEP-0009) apply to these nodes like any others. An
implementation SHOULD let the user leave the `field` attribute out (keeping
the `text` nodes).

### Conformance

- An implementation MAY carry `type` and MAY produce `text` nodes. Both are
  optional; a corpus that relies on them MUST still load and match (with the
  dependent properties absent) in an implementation that doesn't.
- An implementation MAY carry `type` only when its source records type names
  reliably, as above. It MUST NOT carry a name it inferred, and MUST NOT
  represent a view type as a node of its own. (The experimental `view` node
  of the reference implementation, above, predates this and is expected to be
  removed.)
- When it produces `text` nodes, it MUST follow the attribute names and value
  forms above, the placement rules and the privacy rules.
- Matching and extraction are unchanged: `type` is an ordinary attribute and
  `text` nodes are ordinary nodes for selectors, `from: dom.text`,
  `from: dom.attr` and child components.

## Alternatives / deferred

**A separate `view[type="X"]` node (this SEP's first draft; deferred).** A
`view` node placed under the element that represents it, with the type as its
attribute, the view's stored fields as its other attributes, and the view's
`text` nodes as children. It is what today's `sightmap device start --probe`
emits, as an experimental source. The design, kept for the rebuild of the
reference implementation:

```
4 button[identifier="catalog-row-1"] "Socks, Wool, Pair of 2, Acme, Inc., $9.99"
  5 view[type="CatalogRow"]                       item.id="1" item.title="Socks, Wool, Pair of 2" item.price="9.99" maker="Acme, Inc."
    6 text[field="item.title"] "Socks, Wool, Pair of 2"
    7 text[field="maker"] "Acme, Inc."
    8 text[field="item.price"][format="currency USD"] "9.99" value="9.99"
```

| Attribute | Value |
|---|---|
| `type` | The type's unqualified name without generic arguments (`CatalogRow`, not `MyApp.CatalogRow<EmptyView>`). |
| *field path* | One attribute per scalar stored field of the instance, named by its dotted path from the instance (`maker`, `item.title`, `item.price`). Numbers in their shortest round-trip decimal form (`9.99`, `12`), booleans `true` / `false`. A field named `type` is not carried. |

A `view` node would never be interactive and never the target of an action by
itself; its bounds are those of the element it sits under. With stored fields
on the view, a `text` node's `field` names an attribute of its parent, and a
corpus can read a field either from the `view` node's attribute or from the
`text` child. Its privacy rule: a field whose path has a segment naming a
token, password, secret or key carries `<redacted>` (a URL's credential query
parameters too), the implementation MUST NOT add nodes under a secure text
field, and SHOULD let the user leave the field attributes out (keeping `type`
and the `text` nodes). It MUST NOT use the `view` tag for anything else.

Dropped from this proposal for two reasons. It gives each such element a
second node, so a corpus needs a combinator (`switch > view[type="X"]`) for
what is one fact about one element. And the reference implementation could
only place it where the debug graph happened to name the view, so the node is
missing on some screens. A type name belongs on the node it describes, and
comes from a source that records it reliably.

**Type names read from the view debug graph at run time.** The graph inlines
app views, so a name appears for some views and screens and not for others. A
selector by type would then work on one screen and silently match nothing on
the next. Type names come only from a source that records them when the app is
built, so an instrumented session and a capture of the same app agree.

**Stored fields as attributes (deferred).** The `view` node above carries each
scalar stored field of a view. With no `view` node, the only place for them is
the element, which would put values the screen may not show on every element
and widen the privacy surface. The `field` attribute on each `text` node
covers the case that motivated this SEP, reading what a row shows. Fields as
attributes can return with the `view` node if a use needs a value no Text
shows.

**Split the joined label.** An implementation could split the accessibility
label on ", " into child texts. It can't be right: the separator occurs inside
values, and it would invent structure the app never declared. Ruled out.

**Ask apps to keep fields apart.** `accessibilityCustomContent` (iOS) lets an
app attach labelled values ("Maker": "Acme, Inc.") to the row for VoiceOver,
and it does cross the simulator's accessibility bridge, so an out-of-process
reader could expose it as attributes. That is worth supporting as well, but it
needs a change in every app, gives only the formatted strings, and says
nothing about the view type. It complements this SEP rather than replacing it.

**Expose the platform's whole view graph.** SwiftUI's debug graph has ~180
nodes for a three-Text row, almost all framework wrappers whose names change
between releases. Putting it in the tree would make corpora depend on
framework internals. This SEP keeps only the things authors write: their own
view type names (where recorded) and their Texts.

**Do nothing.** Corpora keep patterns over joined labels and are wrong for any
value containing the separator.

## Migration

None required. Existing corpora are unaffected: no implementation produced the
`type` attribute on native nodes or the `field` / `format` attributes before. A
corpus can move from label patterns to child components when its
implementation produces `text` nodes; it degrades to absent properties, not
errors, where they are not produced.

A corpus that selects the experimental `view[type="X"]` node of `device start
--probe` will stop matching when that node goes. This SEP tells authors not to
write such definitions yet.

## Open questions

- Whether `type` includes the module prefix. This SEP proposes the
  unqualified name, with the projection stripping the qualifier a source
  records. The cost is that two modules defining the same name become
  indistinguishable. Corpora should not write definitions by type until this
  is settled.
- Which node carries `type` when a type wrapper encloses more than one
  surviving element (a container view around several elements): none, or a
  structural node (`group[type="SegmentedControl"]`) that the projection
  keeps. A wrapper with one surviving element folds onto it (above).
- Field paths for collections (`tags.0`), which the reference implementation
  does not emit yet.
- Whether `text` nodes should be a hook corpora rely on at all. A source that
  masks text has none, so a corpus keyed on text fails there.
- Android (Compose) equivalents: composable names and their parameters are
  the analogue; nothing reads them yet.

## References

- SEP-0009 (component privacy), SEP-0013 (richer node data), SEP-0024 (route-less views, the native tree's vocabulary).
- Reference implementation: `sightmap device start --probe` (`go/device/probe*.go`, `go/device/probe/probe.m`) produces the `text` nodes and `field` / `value` / `format`. It also emits the experimental `view` node described under Alternatives / deferred, which is not this SEP's form for type names.
- Apple: [`accessibilityCustomContent`](https://developer.apple.com/documentation/swiftui/view/accessibilitycustomcontent(_:_:importance:)-2yx1b).
