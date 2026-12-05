---
id: sightmap-2b73
title: 'Browser-use UX: consistent success feedback + friendly errors'
status: shorn
type: bug
priority: 2
created: '2026-07-26T01:30:23Z'
tags:
- browser
- cli
- ux
- loudness
source: https://github.com/sightmap/sightmap/issues/43
---

Found during full-surface testing against burrito.

1. Silent-success interactions. click, fill, hover, scroll, keypress, wait-for, and tabs resize all print nothing on success (exit 0) — an agent driving the browser gets no confirmation of what happened. Compare navigate/eval/screenshot/tabs-close, which echo. Add a short confirmation line (e.g. 'clicked CartNavButton @ (x,y)' / 'filled FormField#0').

2. Raw Go/CDP errors leak to the user. wait-for timeout -> 'context deadline exceeded'; dialog with none pending -> 'cdp: Page.handleJavaScriptDialog error -32602: No dialog is showing'; network get on an evicted body -> 'daemon returned 500 ... Network.getResponseBody error -32000: No resource with given identifier found'. Wrap these in friendly messages (e.g. 'timed out after Nms waiting for selector X').

3. snapshot --coverage is a silent no-op when ./.sightmap is absent (prints nothing, exit 0). Emit a 'no .sightmap found at ./.sightmap (pass --sightmap-dir)' note. This masqueraded as a failure during testing.

#### 2026-07-26T02:17:13Z

Chip's eval adds concrete interaction CORRECTNESS failures (beyond the feedback gaps already listed): (1) OFF-SCREEN targets silently no-op — browser.Click (go/browser/actions.go L495) computes the node bounds center and dispatches Input.dispatchMouseEvent at those coords with NO scroll-into-view and NO viewport check, so clicking/filling an element below the fold or a carousel card whose center is offscreen does nothing and exits 0. Fix: scroll the node into view (ScrollIntoView exists) and/or verify in-viewport before dispatching, and error if it can't. (2) React-controlled inputs: plain 'fill' exits 0 with the value left empty (needs --clear); fill should detect the value didn't stick and say so. (3) navigate only reports SERVER-side redirects (GetURL after NavigateAndWait); client-side SPA redirects like /login -> / go unreported. These are the 'silent failures where agents live' from the eval — worth prioritizing the off-screen one.

#### 2026-07-26T15:37:50Z

Plane eval adds a distinct interaction-correctness case beyond off-screen: clicking an SPA anchor BY NODE ID frequently does NOT trigger client-side (React Router) navigation (3 of 4 Phase-4 runs, both arms); agents recovered by extracting the href and calling 'navigate'. So 'click' on an <a> can silently fail to navigate even when on-screen. This is the same class the proposed 'click --expect-view' postcondition ([sightmap-3a5f](/sightmap/yaks/3a/sightmap-3a5f.md)) would catch loudly; the underlying fix may be to dispatch a real anchor activation (not just a synthetic mouse event at coords) so the SPA router intercepts it.

#### 2026-07-31T21:46:48Z

Add: 'scroll' silently no-ops on Plane's virtualized list while reporting success — an interaction that does nothing must not report success. Part of the consistent-feedback effort.