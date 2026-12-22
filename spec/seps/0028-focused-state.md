---
sep: "0028"  # keep the quotes: unquoted, YAML reads 0021 as octal 17
title: Focused interactive state
author: Joel Webber (@joelgwebber)
status: Accepted
created: 2026-12-15
updated: 2026-12-22
spec-version-target: 1
related-issues: []
related-discussions: []
---

## Summary

Add a fifth name, `focused`, to the interactive state a node carries and that `from: dom.state` reads. It is `"true"` on the node that is its document's (or shadow root's) active element and `"false"` on any other node that can take focus. [SEP-0013](0013-richer-node-data.md) fixed the four names a node carries (`checked`, `selected`, `disabled`, `expanded`) and [SEP-0017](0017-extract-object.md) made `dom.state` read exactly those, so a fifth name widens a closed set and needs an SEP of its own.

## Motivation

A check on a live page cannot say "focus returns to where it was." Closing a dialog, cancelling an inline edit or dismissing a menu is supposed to hand focus back to the control that opened it, and that is one of the first things a keyboard user notices when it is wrong. Today a corpus can name the opener and the dialog, but nothing it can extract says which element holds focus, so the behavior can be exercised only with page-specific script. The same gap hides a form that autofocuses the wrong field, and a list whose roving focus does not follow the arrow keys.

The four existing state names carry what a control's markup does not: its *current* state ([SEP-0013](0013-richer-node-data.md) observed that such state is a native property, not an attribute, so no `from: dom.attr` can read it). Focus is the same kind of fact: it changes without any attribute changing, and an assistive technology reports it. Carrying it beside the other four lets a property read it and lets a query or a check test it with the machinery that already exists for `checked` and `expanded`.

## Proposal

### Shape

```yaml
# Before: no way to extract which control holds focus
version: 1
components:
  - name: NoteField
    selector: 'textarea.note'

# After
version: 1
components:
  - name: NoteField
    selector: 'textarea.note'
    properties:
      - name: focused
        extract: { from: dom.state, path: focused }   # "true" / "false"
```

**JSON Schema diff.** `$defs.componentExtract` (the `dom.state` branch of its `allOf`): add `"focused"` to the `enum` of the `path` property, giving `checked`, `selected`, `disabled`, `expanded`, `focused`. Nothing else changes: no new `$defs` entry, no required/optional shift, no `oneOf` or union.

**Prose changes to `spec/v1/schema.md`.** The `dom.state` row of the extract-source table lists the fifth name and links this SEP. The "Interactive state" paragraph says "five names" instead of "four" and defines `focused` (below). The mask note says that an attribute called `focused` is still withheld, because `focused` is state, not an attribute.

### Semantics

- **Meaning.** `focused` is `"true"` when the node is its document's (or shadow root's) active element, that is `element.getRootNode().activeElement === element`, and `"false"` otherwise. For an element in an iframe the reference is the iframe's own document, so a control that is focused inside its frame reads `"true"` whichever frame holds the page's focus. A shadow host whose descendant holds focus reads `"true"` for the host in its own tree and the descendant reads `"true"` in the shadow tree, as `activeElement` reports them.
- **Which nodes carry it.** Only a node that can take focus: a natively focusable element (`button`, `a[href]`, `input` other than `type=hidden`, `select`, `textarea`, `summary`, `iframe`, and so on), an element with a `tabindex` attribute (including `-1`), or an element that is `contenteditable`; and a shadow host whose descendant holds focus, which is its own tree's active element. Any other node omits `focused`, as a node that cannot be checked omits `checked`. The document's `body` and root element, which `activeElement` reports when nothing is focused, are such a node unless they can take focus themselves (a `tabindex`). A disabled control can take no focus and reads `"false"`.
- **Current, not initial.** It reflects the focus at the moment of capture. It says nothing about `autofocus` markup or about whether the page or window is active: a document that is not in the foreground still has an active element.
- **Same rules as the other names.** The value is `"true"` or `"false"`, an empty value is omitted, and `focused` is read only with `from: dom.state`, never merged into the node's attributes. It is withheld under `privacy: block` and retained under `mask`, as the other state names are.
- **Offline.** A node captured without focus information omits `focused`; an offline consumer does not infer it.

### Conformance

A conforming SDK that observes a live page:

- MUST carry `focused` on a node that can take focus or is its tree's active element (a shadow host), as defined above.
- MUST NOT carry it on any other node.
- MUST give `from: dom.state` with `path: focused` the carried value, and omit the property when the node does not carry it.

A consumer that cannot observe focus (a static export, a platform without the concept) MAY omit `focused` everywhere. A validator MUST accept `focused` as a `dom.state` path.

Conformance fixture `030-extract-object` gains a `focused` property so that every SDK's validator exercises the new path.

## Alternatives considered

- **Read it with `from: dom.attr`.** An attribute is what the markup says, and focus is not in the markup; no attribute would ever hold the value. This is the same reason [SEP-0013](0013-richer-node-data.md) gives for the other four names, which are likewise native properties.
- **A separate `dom.focus` source.** It would leave the closed set of four alone, but it adds a source (and a row in every consumer's privacy and offline tables) for one boolean that belongs to the same family as the others: the control's current state. Reusing `dom.state` inherits the `block`, `mask` and offline rules unchanged.
- **Compute it in the check, with script.** Works on one browser page and nowhere else, and keeps the question out of the corpus, which exists to name what a page is made of. It is also the gap that motivates this SEP.
- **Carry `focus-within` (the node or a descendant is focused).** Useful, but it is derivable from `focused` over the tree, whereas the reverse is not, and a consumer that wants it can compute it from the nodes it already has.
- **Do nothing.** Checks about focus management stay unwritable in the corpus.

## Migration

None for existing corpora: they read no `focused` and see no change.

- **Validators.** A consumer that rejects an unknown `dom.state` path (the reference validator did) must accept the new name before a corpus can use it.
- **Capture.** A capture that does not observe focus omits `focused`, which is conforming. The reference implementation's schema, validator and browser probe change together; the iOS device helper and the browser extension do not yet carry `focused`, so a corpus that reads it gets no value from them until they do.
- **Tooling we ship.** `spec/v1/sightmap.schema.json`, `spec/v1/schema.md`, the generated `docs/reference/schema.md`, conformance fixture 030 and the authoring skill change in the implementation PR.

## Open questions

- Should a node that merely contains the focused element (`focus-within`) carry a state of its own?
- Should a custom widget whose focus is virtual (`aria-activedescendant`) report `focused` on the active descendant?

## References

- [SEP-0013](0013-richer-node-data.md): the interactive state and its four names, which this widens.
- [SEP-0017](0017-extract-object.md): the `dom.state` source and its `path`.
- [SEP-0009](0009-component-privacy.md): what `mask` and `block` withhold.
- HTML: `Document.activeElement`, `DocumentOrShadowRoot.activeElement`, and the focusable-area definition.
