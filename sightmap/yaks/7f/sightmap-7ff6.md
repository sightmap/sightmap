---
id: sightmap-7ff6
title: browser inject --persist runs once but does NOT re-inject on new documents (broken across navigation)
status: shorn
type: bug
priority: 1
created: '2026-09-03T04:29:54Z'
tags:
- browser
- cli
- daemon
- inject
---

sightmap 0.30.0. 'browser inject --persist' claims to 're-inject on every new document/tab (whole session)' and reports 'persisted as inj-N — re-injected on every new document', but the re-injection never fires: only the initial 'also ran once in the current document' works. Repro (trivial, not site-specific): (1) browser start; (2) browser inject --persist "window.__pmark='FIRED@'+location.host;" ; (3) eval window.__pmark -> 'FIRED@example.com' (initial run OK); (4) browser navigate https://example.org/ ; (5) eval window.__pmark -> undefined ('NOT-FIRED'). Also reproduced on jetblue.com (home -> /booking/flights): after nav, window.__sightkick is undefined, yet a MANUAL 'browser inject --file combined.js' on that same document works and registers tools — so the payload/CSP is fine; only the persist re-injection is broken. inject --list still shows the entry (e.g. 'inj-1 (33476 bytes, 1 tab(s))') after nav, so it's tracked but not applied. Likely the CDP addScriptToEvaluateOnNewDocument isn't registered on the target (or is registered on a stale session/context and lost on navigation). This is the exact primitive the planned 'sightkick browser' wrapper needs (inject runtime+IR once, survive MPA navigations), so persist-across-nav is the blocker. Fix so the persisted script fires at document_start on every subsequent navigation + new tab.

#### 2026-09-03T04:39:28Z

Fixed in PR #316 (fix/inject-persist-page-enable). Root cause: the persisted script was registered via Page.addScriptToEvaluateOnNewDocument on the collector connection, which enabled Runtime+Network but NOT Page. The command returns an identifier regardless (so --list showed it), but scripts only fire on new documents when the Page domain is enabled on that session — so it was inert; only the separate Runtime.evaluate one-shot ran. Matches every symptom (tracked but never fires; manual re-inject works). Fix: enable Page before the add (idempotent; collector drops Page events). Regression test asserts Page.enable precedes the add. Live repro (navigate → marker re-fires) deferred to the upcoming testing pass. Watch: Page-enabled sessions may need 'browser dialog' handling for JS dialogs.