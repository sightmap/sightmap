---
id: sightmap-a3c7
title: 'extract: text on a role-less node silently yields empty (no accessible name)'
status: shorn
type: task
priority: 3
created: '2026-09-01T22:44:45Z'
parent: sightmap-5a89
tags:
- parity
---

A container custom element with no ARIA role (e.g. cb-flight-result-item) has no accessible name, so a declared 'summary: extract text' resolves to empty with no warning. Surprising for authors expecting textContent. Consider a lint/warn when a declared text property resolves empty at capture time, or clarify text = accessible-name in docs.

#### 2026-09-01T23:15:46Z

This is the REAL blocker (reframed + upgraded). sightmap offline 'text' = a11y name (component_props.go returns node.Name), which is EMPTY for role-less leaf spans (.body='Main', .flight-codes='B6 123'). So FareOption.cabin / FlightCard.flight_no extract to '' in snapshot/coverage/bounds. BUT sightkick's RUNTIME text extractor (packages/runtime/src/dom.ts accessibleText) falls back a11y-name -> innerText -> textContent, so the SAME corpus yields cabin='Main' at runtime. The runtime comment claims to 'mirror the lib' but they DIVERGE precisely on role-less nodes. Net: card sub-fields authors pull up are blank/unqueryable in sightmap yet populate+queryable in the compiled tool. Fix: bring offline 'text' to parity (fallback to innerText/textContent), so authoring matches runtime.

#### 2026-09-01T23:48:11Z

UPDATE after fixing the sightkick generator (Comp.prop resolution, sightkick yak-b2a8): the runtime is now UNBLOCKED — it resolves Comp.prop to a relative CSS 'within' and extracts via querySelector + innerText/textContent fallback, so list_flights returns flight_no/stops/duration populated on the LIVE site. But sightmap's OWN offline view (snapshot/coverage/bounds) still shows these blank, because its 'text' = a11y name (node.Name), empty for role-less spans. Net: authoring can't verify these props in sightmap even though they work in the compiled tool. Remaining ask stands: bring offline 'text' to parity (a11y-name -> innerText -> textContent) so snapshot/bounds match runtime.

#### 2026-09-02T01:05:38Z

Cross-ref sightkick yak-88ba (shorn): the sightkick RUNTIME already normalizes text to approximate the lib's a11y name (accessibleText = aria-label||alt||innerText||textContent), verified on burrito. That fix aligned runtime<->lib for NAMEABLE/text-transformed content. This finding is the flip side it didn't close: for ROLE-LESS spans the lib's node.Name is '' (generic elements get no a11y name) while the runtime falls back to textContent ('B6 123') — so they diverge, and it's the runtime fallback that makes jetblue tools work. The remaining ask is lib-side: should sightmap's offline 'text' fall back to text content for role-less nodes so snapshot/bounds match the runtime? It's an a11y-accuracy vs authoring-usefulness tension, not a clear bug — flag for a decision.

#### 2026-09-02T02:39:22Z

Starting implementation. Confirmed probe.js already captures textContent (probe.js:352 computeElemProps + computeTextProps) into ProbeComponent.Text but BuildTree drops it (ComponentNode has no text field). Plan: add ComponentNode.Text, plumb via BuildTree with normalizeText (collapse+trim), resolveExtract text-case falls back Name->Text. Plus switch probe.js element capture textContent->innerText for rendered-text parity (transform+hidden-text), gated on a live perf sanity check. Local-only yak mode confirmed; no yak IDs in commits/PRs/issues.

#### 2026-09-02T02:47:36Z

DONE. Implemented offline text parity: added ComponentNode.Text (post-merge), BuildTree plumbs probe text through a single normalizeText (strings.Fields collapse+trim) at the build boundary, resolveExtract text-case falls back Name->Text. probe.js now captures innerText (rendered; excludes style/script AND non-rendered nodes like <head> whose innerText quirkily returns <style> text) instead of textContent, no textContent fallback (it leaked descendant CSS). Unit tests in match + extract; full suite green, vet clean. Live-verified on jetblue results: 105 role-less nodes carry clean normalized text, 0 style/CSS leaks, ~2.7s probe/extract (no reflow blowup). Shipped: GH #298 -> PR #299 (branch offline-text-parity), changeset minor. Note for follow-up: be35 should drop generator inner_text/text_only aliases and converge on this single text mode.