---
id: sightmap-69e3
title: 'Review: SEP-0021 (a portable selector profile)'
status: shaving
type: task
priority: 3
created: '2026-11-03T16:01:35Z'
tags:
- review
needs: human
---

PR: https://github.com/sightmap/sightmap/pull/493

Some background:
- https://app.notion.com/p/Unified-extract-grammar-one-shape-across-views-components-and-requests-3ebf4b241a5e814f8d0af45cfee5f0a2
- https://app.notion.com/p/Compiler-not-schema-landing-the-SEPs-against-Fullstory-3ebf4b241a5e81f287a5c8311a0a28e8

#### 2026-11-03T16:02:20Z

*delta-sep-review*

kind: move
from: hairy
to: shaving
thread: ksQQxX5S91FEQF-gL7GDNZg6fpLOAEF4CpIBxBCA0aLJyrhJPreUvVwLftHG
---

moved: hairy -> shaving

[fsta-has-warnings](sightmap-69e3/fsta-has-warnings.txt)

#### 2026-11-03T16:32:31Z

*delta:ksQQxX5S91FEQF-gL7GDNZg6fpLOAEF4CpIBxBCA*

Read-through, no verdict yet. Reviewed PR 493 at `ea02c7a` (8 commits, one file: `spec/seps/0021-portable-selector-profile.md`, 363 lines, Draft) against SEP-0009, 0015 and 0023, `spec/VERSIONING.md`, and the two Notion pages. I also built the reference implementation (the `clint/privacy-chain-resolution` branch, #512, which stacks #495/#496/#502) and probed it and headless Chrome.

## What it proposes

- A `capture-baseline` selector profile: one chain of compounds, no commas, ancestor-only, with the target named by type, `#id`, class or attribute. `:not()` takes one simple selector. No `*`, `:has`, `:is`, sibling or structural pseudo-classes, flags or hex escapes. At most 8 compounds and 1,024 bytes.
- Every corpus is validated against it. Out-of-profile selectors are an error on a component declaring `privacy` or `watch`, and a warning (then an error after a deprecation window) on any other component.
- A privacy rule outside the profile covers the whole document (`block`/`mask`) or is ignored (`unmask`). A watch rule outside the profile never fires.

## Decision for Joel: should the whole corpus be bound to the profile?

The SEP rejects "restrict only components that declare `privacy` or `watch`" because turning privacy on later would force a selector rewrite. The cost of that choice is real:

- A naming-only component pays for a recorder limit. It is a warning now and an error after the window.
- Children inherit the parent's selector chain. In the FSTA corpus, `SubtextTracesContainer` uses `main:has([data-testid="subtext-traces-search"])`, and the check reports it on all 20 flattened descendants ([attached](sightmap-69e3/fsta-has-warnings.txt)). Giving privacy to any one of them means rewriting the parent.
- `BugReportForm` uses `:has(#description):has(#comments)` because `@fullstory/components` offers no `data-*` hook. The SEP's migration advice ("an attribute or class on the element itself") is not available to us there.
- It cuts against the "Compiler, not schema" line: a target's limit becomes a corpus rule that every other consumer inherits. That page treats the selector dialect as a compiler diagnostic (`selector-rejected`).
- It also sits uneasily with SEP-0023, which tells authors to fence special cases with `:not()` chains. The profile caps those chains at 1,024 bytes, and 0023 itself notes this.

Lean: apply the profile as a hard rule only to components declaring `privacy` or `watch`, and flatten parent chains for that check. Make it opt-in for the rest, which is what the reserved `selectorProfile` key could do (default: full CSS). Keep the tradeoff in the SEP's Alternatives if Clint disagrees.

## Spec and implementation mismatches

1. **SVG names "match exactly" is wrong.** In Chrome, `svg clippath`, `svg clipPath`, `[viewbox]`, `[viewBox]` and `svg RECT` all match. The validator accepts both the lowercase and the mixed-case spellings, and the reference matcher folds the type. So the SVG list admits a second spelling that the SEP's own rationale ("a name whose only spelling is mixed case gives consumers nothing to disagree about") says is not portable. Either reject the lowercase spelling or say both are accepted and fold. The sentence "compares exactly" for SVG attributes and types needs to change in either case.
2. **Case-insensitive attribute values on SVG/MathML.** The SEP says they compare exactly. Chrome agrees: `rect[type=password]` does not match `<rect type="PASSWORD">`. The reference matcher returns true, because `Element` has no namespace (`attrTestHolds` in `sel_match.go` says it applies to "SVG and MathML included (verified against Chrome)"). That contradicts "Chrome agrees with the reference matcher on every construct". It can only over-match, but the normative sentence cannot be implemented on an `Element` without a namespace.
3. **Quirks mode "only withholds more" is false.** In `BackCompat` mode Chrome matches `.B` against `class="b"`. That reopens more under `unmask`, fires more `watch`, and `div:not(.B)` selects fewer elements, so a `block` rule covers less. Say the profile assumes standards mode, or give the consumer a MUST.
4. **Digit-leading ids, Chandler's open question.** `#shop\.product\.1` is in the profile. `#\31 \.circle` and `#first\ name` are rejected, because there are no hex escapes and `printable-non-hex` excludes space. `[id="1.circle"]` and `[id="first name"]` are in the profile and keyed (`ParseProfileSelector` accepts them). I would answer Chandler that way, not add hex escapes: the terminating-space rule is exactly the sort of detail the profile exists to avoid. The SEP says a message SHOULD name the in-profile alternative, but the hex-escape message says "escape a single character instead", which cannot work for a leading digit. Suggest `[id="…"]` in the message and in the SEP text.

## Smaller points

- "Reproduce from `go/`" lists the parser tests and the fuzzer, not the "Measured cost" table. I could not find the 719-rule/563-privacy harness in the #512 tests; there are benchmarks (`matcher_chain_bench_test.go`) but no obvious match for those numbers. The cost table needs a reproducible command.
- The cost argument is for a Go matcher. For a recording client that calls `Element.matches` in a browser, engines already bucket by the rightmost id, class or tag, so I would ask which consumer actually pays 30-44x. The old-engine and re-implemented-matcher arguments are stronger.
- The baseline table (Chrome 38, Firefox 29, Safari 9, Edge 80) has no source. If it is the Fullstory recorder's support matrix, say so, since the spec is vendor-neutral.
- Type counts as a key, but a `block` on `div` or `mask` on `input` is a huge bucket. That is allowed (`ConstraintType`), warned only for `unmask`. It is worth one sentence in "A keyed subject".
- `selector-universal-subject` is a warning forever on non-capture components, while `selector-not-in-profile` becomes an error. The reason is unstated.
- The reference check reports C7 after flattening (`.a .b .c .d .e .f .g span.h em.i` at 5 levels of nesting trips "more than 8 compounds" on the deepest child, with the parent chain named). That is consistent with the SEP, and worth knowing for generated corpora.

## Checked and fine

- All four Indent findings (watch wording, universal subject including type, mixed-case grammar, evidence counts) are fixed in the current text.
- The 46 case-insensitive attribute names in the SEP match `legacyCaseInsensitiveAttrs` exactly.
- `[tabindex=0]` is rejected and `[tabindex="0"]` accepted, as written. Chrome throws on the first.
- About 55 corpus directories got zero profile diagnostics: all non-fixture `.sightmap` dirs in `subtext/sightmap` (54, checked with the #512 binary), plus storefront, burrito, medcart, topwork, todo, `j15r/site`. FSTA is the exception (the 20 `:has` warnings above). `lane2day`'s olukai corpus does not load at all (YAML type errors), so it is untested.

## Not checked

- The "subsumed" property (every profile selector parses identically under `ParseSightmapSelector`), beyond the handful I ran.
- Fixtures 032 and 036 contents. The #512 branch only.
- Chrome probes were single runs of headless Chrome on this machine, one document each.

#### 2026-11-03T16:32:32Z

*delta:ksQQxX5S91FEQF-gL7GDNZg6fpLOAEF4CpIBxBCA*

kind: ask
needs: human
---

asked: needs human

Three questions before I draft a verdict or comments for Clint (see my note above):

1. **Scope of the profile.** Do you want it binding on every component, as written, or only on components declaring `privacy`/`watch`, with the rest opting in via `selectorProfile`? My lean: privacy/watch only, because FSTA's `:has()` selectors on naming-only parents would otherwise become errors, and a recorder's limit becomes everyone's.
2. **SVG names.** Reject the lowercase spelling of SVG names so each has one portable form, or accept both and fix the "match exactly" wording? My lean: accept both, because Chrome and the reference matcher already do, and drop "exactly".
3. **Chandler's question.** Are you OK with answering "use `[id="1.circle"]`, no hex escapes" and asking for that suggestion in the diagnostic?