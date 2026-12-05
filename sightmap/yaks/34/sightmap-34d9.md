---
id: sightmap-34d9
title: Investigate replacing deepquery.js manual traversal with TreeWalker (simplify + dodge named-property collision)
status: hairy
type: chore
priority: 3
created: '2026-09-10T16:42:19Z'
depends_on:
- sightmap-79a1
tags:
- browser
- shadow-dom
source: https://github.com/sightmap/sightmap/pull/411
---

Followup from PR #411 review. Clint (jurassix) on go/browser/deepquery.js: "we could also use treewalker here if this gives us more trouble in the future"; JW agreed to land the fix and do a followup "to see if we can simplify all this noise." This yak is that followup.

CONTEXT. #411's fix(browser) commit works around a named-property collision: __smDeepQueryAll walked via node.children, and a <form> with a control named 'children' makes HTMLFormElement's [LegacyOverrideBuiltIns] named getter return that control instead of the HTMLCollection -> throws -> blanket catch returns a TRUNCATED result (root cause in [sightmap-79a1](/sightmap/yaks/79/sightmap-79a1.md)). #411 fixes it by traversing via cached Node.prototype/Element.prototype accessors (bypassing the named-getter shadowing). That works but is noisy.

THE IDEA. document.createTreeWalker(root, NodeFilter.SHOW_ELEMENT) traverses via the native tree, so it is structurally IMMUNE to the node.children named-property collision (no prototype-accessor caching needed) and yields light-DOM elements in native document order for free. That is a genuine robustness + clarity win over the current hand-rolled recursion.

CAVEATS / why it is an investigation, not a drop-in:
1. TreeWalker does NOT cross shadow boundaries. We still must detect elements with a shadowRoot and recurse with a fresh TreeWalker per shadow root -- so the recursion does not fully disappear.
2. ORDER PARITY is the hard part. procNode/deepquery.go flattens a node's OWN light-DOM subtree FULLY (each descendant incl. its nested shadow content) BEFORE that node's own shadow-DOM subtree. A single flat pre-order TreeWalker does not naturally give that interleaving (a node's shadow must be emitted after its entire light subtree but before its siblings' content), so the per-scope recursive structure likely stays. Net: TreeWalker cleans up the fragile within-scope iteration, not necessarily the whole shape.
3. Must stay in lock-step with the offline matcher (deepquery.go / procNode) and keep the file function-declarations-only (it is re-eval'd 3x in one tab by sel-probe; a top-level const re-declares -> 'already declared'). Any cached state must live INSIDE the function, as today.

DONE = a TreeWalker-based __smDeepQueryAll/__smDeepQuery that (a) passes browser/deepquery.test.js including the named-property-collision regression AND the shadow-order cases, (b) provably preserves procNode's flatten order (add/keep a shadow-order test), (c) is meaningfully simpler than the cached-accessor version -- else conclude 'not worth it' and record why. Prereqs: land #411 first (depends_on [sightmap-79a1](/sightmap/yaks/79/sightmap-79a1.md)).
