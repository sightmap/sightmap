---
id: sightmap-a15b
title: 'text extract parity: offline resolves the accessible name (aria-labelledby) while the live runtime resolves innerText -- divergent values'
status: shorn
type: bug
priority: 2
created: '2026-09-08T01:13:58Z'
tags:
- extraction
- match
- loudness
---

On jetblue home, 'value: extract text' on TripButton resolves DIFFERENTLY per tool: the OFFLINE sightmap tools give the computed ACCESSIBLE NAME 'Round trip trip type' (aria-labelledby welds the state label + a 'trip type' affordance suffix), while the LIVE runtime (sightkick, what the extension shows) gives the clean innerText 'Round trip'/'One-way'. SEP-0010 defines text = accessible name with innerText fallback, so the offline tool is spec-correct and the runtime deviates -- a PARITY divergence: the captured value depends on which implementation reads it. Consequences: (a) the value that ships to consumers is the runtime's (live) clean form, so that is what matters, but authors reading offline snapshots see the verbose AX-name form and may model against it; (b) even the spec-correct offline value is undesirable here because the AX name is polluted by an aria-labelledby affordance suffix. Actions: make offline + runtime agree on text semantics; and offer a clean-choice extraction (scoped/child) for controls whose AX name welds state + affordance. Third live/offline divergence from JB dogfooding (with d85b offline :has/:not, 79a1 sel-probe under-report); the live runtime is a separate impl (keep cross-repo abstract). Surfaced via sites-be35 directed passes.

#### 2026-09-08T03:18:12Z

*Joel Webber*

Addressed by SEP-0013 (PR #406): add raw_text + PIN text and raw_text so every consumer computes them identically (kills the offline AX-name vs runtime innerText divergence); author picks raw_text for the clean welded-name-free value.

#### 2026-09-10T17:10:12Z

*agent*

VALIDATION (SEP-0013 vs main): raw_text half SHIPPED and matches the SEP exactly — probe.js computes rawText from direct text-node children (nodeType===3), excluding descendant + pseudo; go/match/component_props.go resolves extract=="raw_text" -> node.RawText; validate_component.go accepts it; sightmap.schema.json extract description names it. The text/accname-parity half (this yak's core divergence) is NOT closed on main: extract=="text" still returns AX-tree node.Name with innerText fallback (no DOM-computed pseudo-inclusive accname). That's consistent with the SEP, which frames faithful accname as 'the substantive, deferrable half' an SDK MAY approximate. So: divergence still present at runtime, but SEP-sanctioned as deferred.

#### 2026-09-10T17:28:28Z

*agent*

SHORN: addressed as designed. The offline-AX-name vs runtime-innerText divergence is resolved for authoring by raw_text (the deterministic clean-text escape -- author picks raw_text for the welded-name-free value), which SHIPPED on main and is now documented in the normative spec + SEP-0013 (Accepted, PR #406). The residual -- pinning 'text' itself to a DOM-computed pseudo-inclusive accname so live/offline text agree without raw_text -- is the SEP's explicitly deferrable half (SDK MAY tighten over time); documented in SEP-0013's 'text' section + Implementation status, and intentionally NOT in the a5e1 follow-up (interactive-state only). Regrow if the accname pin warrants its own discrete tracker.