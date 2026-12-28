---
sep: "0012"  # keep the quotes: unquoted, YAML reads 0021 as octal 17
title: Extract path predicates
author: Joel Webber (@joelgwebber)
status: Draft
created: 2026-09-08
updated: 2026-12-28
spec-version-target: 1
related-issues: []
related-discussions: []
---

## Summary

Let a segment of a component extract `path` carry a **predicate** that chooses which match it
resolves to: `Tab[selected=true].label` reads the label of the selected tab, not the first one. The
predicate grammar is the one component queries already use (`[prop op value]`), restricted to the
operators below, and a predicate tests only a **declared property** of the component it is attached
to. A predicate filters; it never changes the result's shape. Whether a path is single- or
multi-valued is still decided by `Name[]` alone, as [SEP-0017](0017-extract-object.md) defines.

This fills the bracket syntax SEP-0017 reserved, which [`schema.md`](../v1/schema.md#component-properties)
and the reference validator reject today. Every path valid today stays valid and means the same
thing. Array-valued results, the other question SEP-0017 left open, are out of scope.

## Motivation

[SEP-0017](0017-extract-object.md) settled how many matches a path reads: a plain segment takes the
first match in document order, and `Name[]` takes every match. It left open **which** match. A
container often holds several same-shaped children, and the value an author wants is on the one in
a particular state:

- the label of the **selected** tab in a tab strip;
- the quantity field in the **Product** section of a form with several sections;
- the SKUs of the cart items in **one category**;
- the value of the field that holds **focus** ([SEP-0028](0028-focused-state.md)).

None of these has an expression today. First-match reads whichever child happens to come first. The
workaround of declaring a narrower component (an `ActiveTab` whose selector matches only the
selected `Tab`) is rejected by SEP-0017: one node matching both `Tab` and `ActiveTab` breaks the
one-match-per-node model, so `Tab` silently loses the node it should have matched.
[SEP-0023](0023-most-specific-definition-wins.md) (Draft) does not remove the need. It makes the
narrower definition win the node cleanly, but then `Tab` is the definition set aside, so every
`Tab`-wide read still misses the selected tab. And a selector sees only markup: it cannot say
`checked` or `focused`, which are interactive state read with `dom.state`
([SEP-0013](0013-richer-node-data.md), SEP-0028).

The case has a second, worse form. A path written against a page with one `Section` resolves
correctly until the page renders two, and then it reads from whichever comes first, or nothing at
all. Whether the property resolves becomes a function of runtime state, which is the hardest kind of
defect to debug. A predicate is the in-place fix: `Form.Section[name=Product].QtyField.value` says
which section was meant.

## Proposal

### Shape

A segment of a `from: component` or `from: component.exists` path may carry one or more predicates
after the component name, and an optional `[]` after those:

```
segment   := Name predicate* ( "[]" )?
predicate := "[" prop op value ( WS ( "i" | "I" ) )? "]"
op        := "=" | "^=" | "*="
```

```yaml
# Before: no way to say which tab, so this reads the first
- name: TabStrip
  selector: '[role="tablist"]'
  properties:
    - name: current
      extract: { from: component, path: Tab.label }

# After
- name: TabStrip
  selector: '[role="tablist"]'
  properties:
    - name: current
      extract: { from: component, path: 'Tab[selected=true].label' }
  children:
    - name: Tab
      selector: '[role="tab"]'
      properties:
        - name: label
          extract: { from: dom.text }
        - name: selected
          extract: { from: dom.state, path: selected }
```

The predicate reads `selected`, a property `Tab` declares. It does not read the DOM. Reaching
interactive state, an attribute, or text from a predicate always goes through a property declared on
the component, so that what a predicate can test is listed in one place: the component definition.

### Grammar

Predicates reuse the component-query predicate grammar used by `sightmap browser` interaction
commands, limited to the operators below (see open question 3), so a corpus has one predicate
language:

| Form | Matches when the property |
|---|---|
| `[prop=value]` | equals `value` |
| `[prop^=value]` | starts with `value` |
| `[prop*=value]` | contains `value` |
| `[prop=value i]` | as above, compared case-insensitively (any operator); `I` is the same flag |
| `[a=1][b=2]` | satisfies every predicate (AND) |

- `prop` is a property name, matching `^[a-z][a-z0-9_]*$` as every property name does. The
  component-query grammar also accepts hyphens; a path predicate does not, since no declared
  property can carry one.
- `value` is required and non-empty. It is unquoted, ending at whitespace or `]`, or double-quoted
  with `\` escaping the next character. A value containing whitespace, `]`, `.` or `"` must be
  quoted. `[prop=]` is malformed.
- The case-insensitive flag is `i` or `I`, separated from the value by whitespace and immediately
  before `]`, as the component-query parser accepts it. Whitespace around `prop`, `op` and an
  unquoted value is insignificant.
- The component-query occurrence index (`#N`) is **not** part of the path grammar. It selects by
  position, which is the brittleness a predicate exists to remove.

A path is tokenized, not split on `.`. A `.` or `]` inside a quoted value is part of the value:
`'Release[version="1.2"].notes'` has two segments. The reference SDK's `ParseComponentPath` splits on
`.` today and changes with this SEP.

`[` and `]` are YAML flow indicators, and a predicate value is often double-quoted, so a path with
a predicate is best single-quoted in YAML in both flow and block style:
`path: 'Tab[label="Sign in"].id'`.

### Predicates filter; `[]` decides shape

A predicate narrows the set of candidates a segment considers. It never changes how many it takes,
and a path's shape stays readable from its `[]` segments alone:

| Path | Shape | Resolves to |
|---|---|---|
| `Tab[selected=true].label` | single | the first `Tab` whose `selected` is `true` |
| `Row[state=active][].amount` + `join` | multi | `amount` of every `Row` whose `state` is `active` |
| `Form.Section[name=Product].QtyField.value` | single | the first `QtyField` in the first `Section` named `Product` |
| `Cart.Item[category=sneakers][].sku` + `join` | multi | every `sku` among the `Item`s in that category |

So a single-valued path never produces several values, whatever the page holds, and a multi-valued
one never collapses to a lone scalar that stands in for a list. A multi-valued path still requires
`join`, per SEP-0017.

`[]`, when present, follows the segment's predicates: `Row[state=active][]`, not
`Row[][state=active]`. The second form is invalid.

### Semantics

- **Candidates.** A segment's candidates are the nodes matched as the named component within the
  node or nodes the previous segment produced, in document order, as SEP-0017 defines. A predicate
  removes every candidate whose property fails it.
- **Evaluation.** A predicate is evaluated against the candidate's own resolved property, after that
  property's `pattern` refinement. A property that is absent (it did not resolve, or it is withheld
  under SEP-0009) fails every predicate, including `[prop*=""]`. The component query reads a missing
  property the same way for these three operators: it matches nothing but `!=`, which this SEP does
  not take (see open question 3).
- **Ordering and cycles.** Properties already resolve bottom-up, because a path addresses only
  descendants (SEP-0010). A predicate reads a property of a node beneath the one resolving the
  path, so it adds no new ordering constraint and cannot form a cycle.
- **`component.exists`.** A predicate on an `exists` path is valid: `Tab[selected=true]` yields
  `"true"` when some `Tab` is selected. `[]` remains invalid on an `exists` path, since its result
  is not a set of values.
- **Omission (unchanged).** A path whose predicates remove every candidate resolves to nothing and
  omits the property, as any unresolved path does.
- **Static resolution.** A consumer that compiles a property ahead of time into selectors
  (`Corpus.ResolveComponentRead` in the reference SDK) cannot express a predicate, because the
  property it tests may be interactive state or a refined text. It reports a path with a predicate
  as unsupported (`component-read-unsupported`), as it already does a multi-valued path that mixes
  `Name[]` with plain steps. It does not guess a selector.

### Validation

- A predicate's `prop` must name a property **declared on the component the segment resolves to**,
  as `component-path-unresolved` and `component-path-ambiguous` resolve a segment. Otherwise the
  path is rejected with `extract-predicate-unknown`, naming the component's declared properties.
  There is no exception for the reserved `value`: extraction is tree-closed (SEP-0010), so a
  predicate can only test a property that resolves from the tree, and the accessibility value is
  not one unless the component declares `value` (a declared `value` overrides it, per
  [`schema.md`](../v1/schema.md#component-properties)). Declare it like any other property.
  SEP-0007 (Draft) limits its `signals:` filters to declared properties for the same reason: without
  the check, a predicate naming a renamed property passes and the path silently never resolves.
- A malformed predicate (unknown operator, empty `prop`, missing value as in `[a=]`, unterminated
  quote) or a misplaced `[]` is rejected with `component-property-extract-invalid`, the code
  SEP-0017's rejection of a bracket in a path segment already uses; the message names the fault.
- `extract-privacy-withheld` extends to predicates. A predicate on a property every capture
  consumer withholds (per the SEP-0017 privacy table) never matches, and the warning says so. This
  matters more for a predicate than for a read: privacy decides not only whether a value comes back
  but which node the path selects.

### JSON Schema

`path` stays a string and its grammar is validated by the SDK, as SEP-0010 and SEP-0017 arrange, so
no `$defs` entry gains or loses a property, a `required` entry, an `enum` or a union. The one change
is prose: `$defs.extract.properties.path.description` mentions that a component path segment may
carry predicates, and `spec/v1/schema.md`'s path paragraph replaces "a bracket with content ... is
reserved for path predicates and is invalid" with the grammar above. Those edits, and a one-line
example in `spec/v1/examples/`, land with the implementation, not with this Draft.

## Conformance

A conforming SDK MUST:

- Parse path predicates with the grammar above, tokenizing so that quoted values may contain `.`,
  `]` and whitespace.
- Evaluate each predicate against the candidate's resolved, refined property; treat an absent or
  withheld property as failing; AND repeated predicates; and compare case-insensitively under `i` or
  `I`.
- Apply predicates before a segment takes its first match or, with `[]`, every match, leaving the
  path's shape as SEP-0017 defines it.
- Accept predicates on `component.exists` paths.
- Reject `extract-predicate-unknown` for an undeclared predicate property, and reject a malformed
  predicate, a missing value or a `[]` placed before a predicate with
  `component-property-extract-invalid`.
- Extend `extract-privacy-withheld` to predicate properties.

A conforming SDK MUST pass the conformance fixtures this SEP adds. It reserves
`043-extract-predicates` (a tab selected by property, quoted `.` and `]` in a value, `i` and `I`,
repeated predicates, `exists` with a predicate), `044-extract-predicates-invalid` (`[]` before a
predicate, an undeclared property, a predicate on an undeclared `value`, `[a=]`, an unknown
operator, an unterminated quote) and `045-extract-predicates-privacy` (a predicate on a withheld
property). They are not in this PR: `go/sightmap/spec_conformance_test.go` executes every
`*-extract-*.fixture`, so they must arrive with the validator that produces these diagnostics, or
`go test` fails. They land with the Go implementation, in a separate PR, and are required before this
SEP moves to Accepted. Until then the numbers stay reserved and listed here.

## Alternatives considered

- **A narrower component per state** (`ActiveTab`). Rejected by SEP-0017: one node matching two
  components breaks one-match-per-node. SEP-0023 resolves the collision but leaves `Tab` without the
  node, and a selector cannot see interactive state.
- **Predicates over attributes or state directly** (`Tab[@aria-selected=true]`, `Tab[:checked]`).
  Rejected. It would make extraction a second place DOM detail is spelled, beside selectors, and
  the component definition would no longer list everything a path can depend on. Declaring the
  property costs one line and makes the dependency visible.
- **A positional index** (`Tab#2`, `Tab[2]`). Rejected for the brittleness above; positions change
  when a page adds a row, which is the case predicates are for.
- **Letting a predicate imply multi-valued.** Rejected. A path's shape would then depend on how many
  candidates the page holds, so the same corpus would emit a scalar on one page and several values
  on the next.
- **The full component-query operator set now** (`!=`, `>=`, `<=`, `>`, `<`). Deferred, not
  rejected: see open question 3. The three operators here mean the same in a path and a query, which
  is the whole claim of "one predicate language"; `!=` would split them unless the missing-property
  rule is decided first.

## Migration

None. Every path SEP-0017 accepts is unchanged; predicates occupy syntax SEP-0017 rejects today.
Older SDKs reject a path with a predicate as invalid (`component-property-extract-invalid`), per
SEP-0017's reservation, so a corpus using predicates needs an SDK that implements this SEP.

Reference SDK: `sightmap.PathSegment` (exported) gains the segment's predicates, and
`ParseComponentPath`, the validator's path check and the matcher's path walk change together. The
matcher can evaluate a predicate with `compquery.Predicate.Match` over the candidate's resolved
properties, so the three operators behave as in a query. The authoring skill and the docs' schema
page change with the implementation.

## Open questions

None remain open. The three below were raised in review and are settled; they stay numbered so
references to them hold.

1. **Backtracking. Resolved: out of scope, deferred to its own SEP.** A plain segment takes the
   first candidate even when the rest of the path does not resolve beneath it: `Form.Section.QtyField`
   omits the property when the first `Section` has no `QtyField`, even if the second does. A segment
   could instead take the first candidate whose remaining path resolves **structurally** (nodes
   exist and predicates hold, not values non-empty). That would turn an intermittent omission into a
   stable value, and make the matcher agree with `ResolveComponentRead`'s selectors, which already
   find the later match. "Structurally" matters: falling through on an empty value or a
   privacy-withheld one would silently read a different node, which is worse than omission. It
   changes what an existing path resolves to, so it is not covered by "every path valid today means
   the same thing", and this SEP does not adopt it. A later SEP decides it.
2. **An ambiguity diagnostic. Resolved: no normative diagnostic.** This SEP defines no
   `extract-ambiguous`. It cannot be a validation error, since it depends on the page, and the spec
   has an evaluating SDK omit an unresolved value without a diagnostic. Tooling MAY report one when a
   single-valued segment had more than one candidate, which points an author at exactly the
   predicate this SEP adds.
3. **More operators. Resolved: `=`, `^=` and `*=` for now.** The component-query grammar also has
   `!=` and the orderings `>=`, `<=`, `>` and `<`, which path predicates leave out. A later SEP
   adds them in one change that covers component queries, extract paths and SEP-0007's `filter:`
   (equality and membership only today), so a corpus keeps a single predicate language. That SEP
   also decides whether a missing property fails `!=`: a query reads a missing property as empty, so
   `[note!=x]` is true without a `note`, while this SEP makes an absent property fail every
   predicate. For `=`, `^=` and `*=` the query and this SEP already agree on absent properties.
   Suffix (`$=`) is in neither grammar.

The conformance fixtures are a plan, not a question: see [Conformance](#conformance).

## References

- [SEP-0017](0017-extract-object.md): the extract object, `Name[]` and `join`, and the reservation
  of predicate syntax this SEP fills.
- [SEP-0010](0010-tree-closed-component-properties.md): tree-closed properties and path resolution.
- [SEP-0009](0009-component-privacy.md): privacy and withheld values.
- [SEP-0013](0013-richer-node-data.md) and [SEP-0028](0028-focused-state.md): the interactive state
  a predicate reaches through a declared property.
- [SEP-0023](0023-most-specific-definition-wins.md): why a narrower component is not the answer.
- [SEP-0007](0007-signals.md): `signals:` filters, the other predicate language.
- Component-query grammar: `go/compquery` and the `sightmap browser` interaction docs.
