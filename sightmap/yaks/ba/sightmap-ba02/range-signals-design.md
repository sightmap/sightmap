# Range Signals — Design Synthesis (ba02)

Consolidated description of the range-signals design and its open questions.
The canonical, iterated sources are the three docs on branch `proposal/range-signals`:
`spec/seps/draft/range-signals-{teaser,examples,grammar}.md`. This file is the
single-page synthesis for the herd; the examples doc (EX1–EX6) remains the
semantics ground truth — every rule below is checked against it.

Workstreams: vocabulary (`d1a8`) · attributes/provenance (`839d`) ·
subject-vs-context (`9811`) · tags-as-set-attrs (`af7a`) · predicate language
(`3b02`) · emission (`9a91`) · window/session (`e8e8`) · absence (`3dae`) ·
areas-as-use (`f8ff`) · examples catalog (`6bf3`).

---

## 0. Thesis

One primitive — the **signal** — at every level. Point signals the pipeline
already emits (`navigate`/`click`/`network`/`exception`/`console`) roll up, via a
single rule shape, into behavior (`rage-click`), intent (`rage-declined`),
cross-navigation (`ping-pong`), and "areas" (`area.checkout`). **Areas are not a
new construct** — they're the broadest time-range signals. Derived signals are
themselves typed vocabulary members, so a higher rule references a lower signal by
name exactly as it references a primitive. Acyclic stratification (layer N built
only from ≤ N−1) is the termination guarantee.

---

## 1. The unified rule

```
rule    = name: dotted-ident
          [ within: duration ]        # window; opens at t0
          match: binding+             # bindings over the input stream
          [ until: matcher ]          # abort + segment (no emit)
          [ where: pred ]             # emit gate; default = true
          [ by: attr-ref ]            # partition (one instance per key) — NOT yet formalized
          emit: emit-spec

binding = binding-name ":" matcher [ quantifier ]   # quantifier: + | * | ? ; absent = exactly one
matcher = kind-ident [ "where" pred ]               # kind-ident from the consumer vocabulary
```

**Point signal = the degenerate case:** one binding, no quantifier, `where`
optional, tag in place. That is exactly today's SEP-0007 `signals:` rule with
`filter: {k: v}` rewritten as `where: k == v`. The point layer is a strict subset
and can ship first (#114 is the seed).

```yaml
# SEP-0007 today                          # under this grammar
signals:                                  - name: checkout.payment.declined
  - name: checkout.payment.declined         match: { r: network where
    ref: CheckoutPayment                             name == CheckoutPayment
    filter: { status: declined }                     and status == declined }
    tags: [defect]                          emit: { tags: [defect] }   # tag r in place
```

---

## 2. Vocabulary — typed per-kind schema (`d1a8`)

The **consumer** declares the primitive signal vocabulary as a per-kind attribute
schema. Opaque to the spec except its shape. This is what makes predicates
statically checkable and gives counts/comparisons/time a typed home. It reframes
a downstream consumer's "hot columns" as schema, not privileged struct fields.

```yaml
# illustrative consumer vocabulary
vocabulary:
  navigate:  { }                                    # subject: view (context)
  click:     { selector: string, text: string }     # subject: component
  network:   { method: string, url: string, status: int, duration: duration }  # subject: request
  exception: { message: string, stack: string }     # subject: message
  console:   { level: string, message: string }
```

Static typing pays off immediately: `network where status >= 500` type-checks;
`click where status >= 500` is rejected at authoring time (no `status` on `click`).

**Open:** how a vocabulary is declared and how a corpus states which vocabulary it
targets.

---

## 3. Attributes — provenance & namespace (`839d`)

One flat, typed attribute map per signal, written by three provenances:

| provenance | source | addressing |
|---|---|---|
| built-in | platform, from the raw event (`click.text`, `network.status`) | **bare** (`status`) |
| property | extracted from the matched sightmap entity's `properties:` | **qualified** `Name.property` |
| authored | set by a rule's `emit`/tags | bare |

Collisions are real **even in the single-match case** — a `click`'s built-in
`text` vs a `ProductCard` property also named `text`:

```yaml
components:
  - name: ProductCard
    selector: ".card"
    properties: [ { name: text, extract: text }, { name: price, extract: ".price" } ]

# click's built-in text (the clicked label) vs ProductCard.text (card's extracted text)
- name: cheap-card-click
  match: { c: click where name has ProductCard and ProductCard.price < 10 }
  #                          ^ built-in name-set        ^ qualified property
  emit: { tags: [bargain] }
```

Rule: property attrs are addressed qualified (`Name.property`); built-ins stay
bare; unqualified property access is sugar only when unambiguous.

---

## 4. Subject vs context, set-valued (`9811`)

Split an input's names by **role, not type**:

- **subject** — what the signal is *about*. One object-type per kind, fixed by
  substrate: `click`→component, `network`→request, `exception`→message. It is
  **set-valued**: a node matches `ProductCard` *and* `StarredProductCard`; a view
  is `DocsView` *and* `ProductReturnView` (subtype-by-name-set is a deliberate
  modeling primitive).
- **context** — ambient `view` / `origin` present on every signal regardless of kind.

Keeping these as distinct roles is what avoids type-tagging a flat `Names` bag
(cf. `Signal.Names` in a downstream consumer). Multi-match needs per-input negation on the name
set:

```yaml
# a return-flow page that is a special case of docs, minus the generic docs case
- name: return-help.viewed
  match: { v: navigate where name has DocsView and not name has ProductReturnView }
  emit: { tags: [docs-generic] }
```

---

## 5. Tags = set-valued boolean attrs (`af7a`)

`tags: [defect]` ≡ `defect in tags`. Static tags = unconditional set; SEP-0007
`filter`+`tags` = conditional set; derived `emit.tags` = set-on-fire. Tags are the
degenerate corner of a general attribute setter. Model internally as one
distinguished set-valued attr; **keep `tags:` as authoring sugar**.

**Open:** whether/when to expose a general `set: { severity: high }` authoring form
(mostly earns its keep on derived signals where the value is computed).

---

## 6. Predicate & projection language (`3b02`)

Two predicate scopes:
- **binding-scope** (`matcher`'s inline `where`): one input; refs are bare
  built-ins / `name` / qualified props of *that* input.
- **rule-scope** (`where:`): the accumulated bindings; refs are `binding.<...>`,
  aggregates, `exists`, lifecycle predicates.

```
pred    = or ; or = and {"or" and} ; and = unary {"and" unary} ; unary = ["not"] atom
atom    = "(" pred ")" | comparison | membership | existence | lifecycle | regex
comparison = value cmp literal            cmp = == != < <= > >=
membership = nameset ("has"|"in"|"not in") (ident|list)
existence  = "exists" binding-name
lifecycle  = "elapsed" | "closed" | "session.ended"
regex      = value "~" string             # RE2 (align w/ SEP-0006)
value      = attr-ref | aggregate
aggregate  = ("count"|"sum"|"min"|"max"|"avg") "(" [value] ")"
           | binding-name "." ("count"|"first"|"last") ["." leaf]
nameset    = [binding-name "."] "name"
```

Operators are gated by attribute type (checkable because of the vocabulary):

| type | operators |
|---|---|
| string | `==` `!=` `~` |
| int / duration / number | `==` `!=` `<` `<=` `>` `>=` |
| bool | `==` `!=`, bare truthiness |
| set (`name`, `tags`) | `has` / `in` / `not in` |

**Projection is explicit, never an implicit merge** — you build the emitted
signal's attrs via bindings/aggregates, so derived signals never shadow.
`decline.amount` (scalar binding) is fine; a scalar leaf on a *quantified* binding
must go through an aggregate (`clicks.count`, not `clicks.amount`).

---

## 7. Emission — continuous-eval / emit-once (`9a91`)

The keystone. Replaces the earlier "complete-then-eval" framing.

**Domain invariant (robustness):** an input is visible to a rule **iff it matches
one of the rule's bindings** (including `until`). Everything else is invisible — a
stray console log can never open, advance, or break a run.

**Lifecycle.** open at first binding match (`t0`) → accumulate (skip-till) →
evaluate `where` after every consumed input *and* at synthetic ticks on
`within`-expiry / session-end → **emit the first time `where` is true, then
close**. `until` first ⇒ abort (no emit) and allow a fresh instance to open
(= segmentation). Window/session reached with `where` never true ⇒ discard.

There is **no privileged terminal binding.** "Fire when X" = `where: exists X`;
"fire at the window" = `where: elapsed and …`. Timing is a consequence of what
`where` references — no emission modes to choose from.

**Roles, disentangled** (this bit us in EX4):

| role | where it lives |
|---|---|
| closer that **emits** | a plain binding referenced in `where` (area's `away`) |
| closer that **aborts** | `until:` (rage's stray click) |
| plain evidence | a binding referenced in `where` (`decline`) |

**Emit strategy defaults by arity:** single-input → **tag-in-place** (no new
element; = Clint's `Signal.Tags` union — this is why areas don't explode volume);
multi-input → **mint a span** carrying `[t0, t1)`, whose logical `when` = **span
end**. Spans are admissible only when closed by an explicit positive delimiter,
never by implicit "run until any non-match."

```
emit-spec = [ tags: list ] [ attrs: { (key: value)* } ] [ as: (tag|mint) ]  # default: arity-based
```

---

## 8. Window & session (`e8e8`)

- Input sequence = a **session** = finite, **totally-ordered** sequence of L0
  primitive signals.
- ms timestamps do **not** give a total order (ties are inevitable) → the input
  model needs an explicit monotonic **ordinal tiebreak**, or two SDKs disagree on
  sequence matches.
- Only L0 primitives enter the base sequence; derived signals are computed from it
  and slotted into higher strata (their `when` = accepting input, or span-end for a
  minted span).
- **Lifecycle predicates in `where`** (`elapsed`/`closed`): required for bounded
  absence (EX6) and final-count (EX5). Without `elapsed`, absence misfires at `t0`.
- Session boundary is defined by the consumer.

---

## 9. Absence & negation (`3dae`)

Two tiers, kept distinct from safe per-input predicate negation:

- **bounded not-followed-by** ("A then no B within W", fires at W-expiry) — single
  pass, terminating → **admissible in v1** (EX6). Covers most friction signals.
- **unbounded/session absence** ("X never happened") — needs a boundary; cleanest
  is a synthetic **`session-end` primitive** so "never-X" becomes an ordinary
  sequence with `session-end` as terminal. `expect.never` stays a consumer
  assertion otherwise.

---

## 10. Areas as a use, not a construct (`f8ff`)

An area = a signal tagging member activity (`area:auth`) plus a downstream
consumer fold (index vectors, coverage funnel, deviation) keyed on that tag. Two
emit strategies from the one membership fact:

- **(a) tag-in-place** on each member signal (Clint's `Signal.Tags` union; cheap,
  no new elements), or
- **(b) mint one span** per contiguous member run closed by navigate-away (EX4;
  better for "did the session contain this area, and over what period").

Rendering can nest intervening signals by time-containment `[t0,t1)` without
stamping them. Both are out-of-spec rendering concerns; the spec just emits
membership + span.

**Runtime gap (Clint's):** ambient `view` enrichment isn't wired — enrichment
consults only components + requests and is route-blind — which blocks
area-by-view-membership until fixed. Reconcile with the SEP-0008 draft (membership
currently proposed as view-refs only).

**Open:** does *anything* about areas need to live in the spec at all?

---

## 11. Worked examples (ground truth — full traces in `range-signals-examples.md`)

| EX | exercises | rule (compressed) | trace → emission |
|---|---|---|---|
| EX1 | point / tag-in-place | `match: {r: network where name==CheckoutPayment and status==200 and outcome==declined}` `emit:{tags:[defect]}` | `network(…declined)@12` → tag `defect` onto `network@12`; **no new signal** |
| EX2 | `+`, `exists`, cross-binding, projection | `clicks: click+ where name has PayButton` / `decline: network where …declined` / `where: clicks.count>=3 and exists decline` | `click@1,2,(log@2.5),3, decline@4` → **emit@4, span[1,4], attempts=3**; 2-click trace → no emit |
| EX3 | `until` abort+segment | EX2 + `until: click where not name has PayButton` | `click@1,2,3, click(Other)@3.5` → **abort, no emit** |
| EX4 | span; closer **emits** via `where` binding | `body: navigate+ where name in [Login,VerifyDevice]` / `away: navigate where not …` / `where: body.count>=1 and exists away` | `…Login@6,(click@7),Verify@9,Dashboard@12` → **emit, span[6,9]**; completion@12, logical `when`=9 |
| EX5 | prompt vs final (`elapsed`) | `clicks: click+ where name has PayButton` / `where: clicks.count>=3` | monotone → **emit@3rd**; swap to `where: elapsed and clicks.count>=3` → **emit@t0+10s** |
| EX6 | bounded absence | `submit: change where name has PasswordField` / `success: network where name==Login and status==200` / `where: elapsed and not exists success` | submit then success → no emit; submit then silence → **emit@window** |

Two examples to add next (keep aggregates/regex honest — none of EX1–6 use them):
- **EX7** — `sum`/`avg` (e.g. total `decline.amount` across retries, or avg request `duration`).
- **EX8** — `~` RE2 string match (settling glob-vs-regex).

---

## 12. Chunking into SEPs (grammar §6)

Dependency-ordered so reviewers never face the whole space at once:

1. **Vocabulary** — consumer-declared typed per-kind schema. Foundational.
2. **Attributes & enrichment** — provenance, qualified `Name.prop`, subject/context, tags-as-set-attrs.
3. **Point signals** — retrofit SEP-0007 onto 1+2 (`filter`→`where`, single binding). *Smallest, ships first; #114 is the seed.*
4. **Composite signals** — the big one: bindings, quantifiers, `where`, `until`, `within`, aggregates, `emit`, `elapsed`, continuous-eval/emit-once.
5. **Areas / usage** — likely docs-only patterns on top of 3+4.

---

## 13. Open questions (consolidated)

**Grammar / language**
- Ordered vs unordered `match:` — lean unordered set + `.when` in `where`.
- glob vs RE2 for string match — lean RE2, align with SEP-0006.
- Does `until` need its own `where`, or just a matcher? (EX3 only needs a matcher.)
- Require qualification for property access always, or allow unambiguous-sugar?
- Settle the numeric/comparison/**time** operator set **once** across point + composite + areas.
- Formalize `by:` partition (rage-click per target; ping-pong "exactly two views").

**Model / semantics**
- Ship a bindable `session-end` primitive (folds unbounded absence into a normal binding)?
- Streaming realizability of span-end `when` (EX4: ends@9, learned@12) — deferred, but flagged.
- Multiplicity in `attrs` projection: scalar leaf on a quantified binding must force an aggregate — confirm the rule and its diagnostic.

**Vocabulary / attributes**
- How is a vocabulary declared and bound to a corpus?
- Whether/when to expose a general `set: {k: v}` authoring form beyond `tags:`.

**Areas**
- Does anything about areas belong in the spec, or is it entirely consumer-fold + rendering?
- Requires ambient `view` enrichment (currently unwired, route-blind); reconcile with SEP-0008.

**Scope / provenance carried in**
- SEP-0007 stays **Draft** deliberately; `filter:`→`where:` unification is the retrofit path.
- Multi-match stays in (StarredProductCard, DocsView⊃ProductReturnView); consequences absorbed via set-valued subject + per-input negation.
- No general automata — bounded **regular-over-events** only (convergence + two-SDK agreement).
