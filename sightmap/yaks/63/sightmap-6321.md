---
id: sightmap-6321
title: 'Extract grammar: scoped-text / split-list / regex-capture / normalize primitives for multi-valued & noisy text'
status: shorn
type: feature
priority: 2
created: '2026-09-07T01:53:27Z'
tags:
- extraction
- properties
- spec
---

Feeds sites-be35 (tool-first authoring epic), child on extraction primitives. Grounded in mis-parses from the current jetblue signal output.

Today extract is exactly {text, attr=NAME, Child.prop, exists:Child} with NO raw sub-selector and NO text-splitting/transform; 'text' falls back to the whole rendered innerText when a node has no accessible name. That produces:
- PriceSummary total='Price SummaryFlights ATL-FLL, sep...' -- innerText fallback dumps the entire container subtree. Wants a SCOPED text (a specific descendant) or, today, promoting a child; but the failure mode should at least be visible.
- flight_no='JetBlue B6 2097, B6 514' -- a multi-valued field (two segments) collapsed into one string. Wants a SPLIT / list-valued extract (one value per segment), which also feeds multi-segment signal context.
- stops='1 Stop' -- near-miss; wants a NORMALIZE/number transform (-> 1) so time/stop-count requests can compare.
- FareOption label='MainStandard seat 24,900 pts +$11.20' -- concatenated cabin+price+perk; wants REGEX/CAPTURE or structured child extraction into cabin/price/perk (some already promoted: FareOption cabin/price exist, so partly authorable).

Deliverable: design which of these are genuinely new CORE primitives vs authorable-today-by-promoting-a-child. Candidates: (1) scoped-text that does not dump the subtree (or a louder signal when text falls back to full innerText), (2) split -> list-valued property, (3) regex/capture extract, (4) a normalize/number transform. Keep tree-closed + offline (SEP-0010). Per-case decide primitive-vs-authoring. This is the smallest set that turns the jetblue mis-parses into clean, comparable values.

#### 2026-09-07T01:54:36Z

Owning thread: sites-3b2c (extraction primitives) under epic sites-be35 (sites herd).

#### 2026-09-08T01:13:59Z

*Joel Webber*

Extraction gap (JB home pass, JW-confirmed): a stateful control's SIGNAL can be a native DOM PROPERTY, not text/attr. PointsToggle checked-state is native .checked with NO aria-checked attr -> unreachable by the text/attr= extract modes. Add a way to read native/DOM-property state (checked/selected/value-as-property) so 'state = signal' is actually extractable.

#### 2026-09-08T02:23:21Z

*Joel Webber*

PROPOSAL DRAFTED: joel/notes/property-extraction-primitives.md (pre-SEP, successor to SEP-0010). Key framing: our target cases ARE SEP-0010's three explicitly-deferred open questions -- path predicates, aggregates (multi-match), richer text -- plus interactive-state (adjacent). Resolves each INSIDE the tree-closed/offline invariant, and gets normalization by REUSING the request RE2 pattern mechanism (SEP-0005/6), NOT the removed fixed-transform vocabulary (the 'mess'). Five primitives: (1) multi-match PATH[].prop [array-vs-join = the one big decision], (2) path predicates (reuse query grammar), (3) raw_text + text-parity fix (a15b), (4) interactive state as carried attrs (checked/selected/... -> attr=checked, no grammar change), (5) pattern capture (identical to requests). Decomposition is mostly authorable today -> pair with a subtree-dump lint. Next: settle the open decisions, then file the SEP issue.

#### 2026-09-08T03:18:12Z

*Joel Webber*

DECOMPOSED into 3 Draft SEP PRs (direct/boiled-down style, JB-scrubbed examples): SEP-0011 pattern capture (PR #404), SEP-0012 extract path selection = predicates + multi-match/arrays (PR #405), SEP-0013 richer node data = raw_text + pinned text + interactive-state attrs (PR #406). Decomposition framing dropped (it's a lint/guidance item, not spec). Proposal doc: joel/notes/property-extraction-primitives.md. Next: SEP Review process; implementation follows acceptance.

#### 2026-09-10T17:10:13Z

*agent*

VALIDATION (SEP-0013 vs main): of the SEP's two node-data additions, only raw_text landed. Interactive-state attributes (checked/selected/disabled/expanded via attr=) are NOT implemented: CDP surfaces them as AX *properties* and mergeA11Y stashes them in compNode.Properties, but extract 'attr=NAME' reads node.Element.Attrs (populated only from literal DOM attributes in probe.js). So native .checked-with-no-attribute — the exact case this yak/SEP targets — stays unreachable. The SEP states interactive-state as an unhedged MUST, so SEP-as-written now over-claims vs the reference impl. Also: normative spec spec/v1/schema.md never got a raw_text row (grammar table lists only text|attr|PATH.prop|exists) — a real spec/impl doc gap regardless of the state question.

#### 2026-09-10T17:28:28Z

*agent*

SHORN: design/decomposition deliverable complete. The question -- which extraction gaps are genuinely new CORE primitives vs authorable-today -- was answered and decomposed into SEP-0011 (pattern capture), SEP-0012 (path selection), SEP-0013 (richer node data). Of SEP-0013's node-data additions, raw_text SHIPPED on main (probe.js direct-text-node compute; matcher; validator; JSON Schema) and is now in the normative spec (spec/v1/schema.md extract grammar). The interactive-state primitive (native checked/selected/disabled/expanded via attr=) is NOT yet implemented -- split into follow-up [sightmap-a5e1](/sightmap/yaks/a5/sightmap-a5e1.md) / GH #443 and recorded in SEP-0013's Implementation status. SEP-0013 flipped to Accepted (PR #406, cleaned to a 2-file + docs diff).