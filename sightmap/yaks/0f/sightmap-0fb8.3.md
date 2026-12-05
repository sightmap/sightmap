---
id: sightmap-0fb8.3
title: '''Browser interaction: SPA anchor activation + navigate reports client-side'
status: shorn
type: bug
priority: 2
created: '2026-07-26T19:03:03Z'
parent: sightmap-0fb8
tags:
- browser
- cli
- ux
source: https://github.com/sightmap/sightmap/issues/43
---

Split from [sightmap-2b73](/sightmap/yaks/2b/sightmap-2b73.md) (the correctness pieces that need a full SPA to validate; feedback/friendly-errors, off-screen scroll+verify, and fill value-readback all shipped). Two items: (1) clicking an SPA anchor (<a href>) by coords frequently does NOT trigger client-side (React Router) navigation, so 'click' on a link can silently fail to navigate even on-screen; fix by dispatching a real anchor activation (element-level) that the router intercepts, rather than only a synthetic mouse event at coordinates. (2) 'navigate' only reports SERVER-side redirects (GetURL after NavigateAndWait); client-side SPA redirects like /login -> / go unreported — re-check the URL after a short settle and report the final URL. Both need a real SPA with links/redirects (Plane or top-five) to validate; burrito has neither. Origin: Plane eval Phase 4 + full-surface testing.

#### 2026-07-27T22:29:09Z

Shipped as PR #84 (branch spa-nav). PUSHED BACK on the 'element-level activation' framing: live testing on Plane (Next.js) proved CDP coordinate clicks AND element.click() DO trigger client-side routing correctly — the URL just settles ~1s later. So the real gap is REPORTING async nav, not the activation mechanism. Fix: added browser.AwaitNavigation (waits Page.frameNavigated/navigatedWithinDocument + grace for chained redirects). click now detects <a href> targets and appends '→ navigated to FINAL'; non-link clicks return immediately (0.08s, no tax/false report). navigate now catches client-side redirects after loadEventFired. Click returns link bool. Skills+docs updated, mirror regenerated. Validated live: navigate / → reports redirect to /gnusto/; sidebar link click → reports profile nav. ENV FINDING (separate): default headless window is 756px wide → apps render in mobile layout (sidebar off-canvas → false 'off-viewport' click refusals); use 'browser tabs resize 1440 900'. Also noted: the daemon gets reaped between separate shell invocations (nohup insufficient) — had to run live validation in one shell. Awaiting merge.

#### 2026-07-28T00:14:10Z

REWORKED after design review (PR #84 force-updated). Dropped the implicit <a>-gated click auto-wait entirely — it's the unpredictable path Playwright/Selenium deliberately avoid (act and wait are separate). Final approach: (1) navigate keeps client-side-redirect reporting (via browser.AwaitNavigation); (2) click is dumb again (act + report + loud covered/off-screen errors, no nav wait/guess); (3) NEW: wait-for --view <Name> and wait-for --component '<Query>' (corpus-aware, auto-retry) are the explicit step boundaries after a navigating action; --url/--selector/--load remain the raw forms. Validated live on Plane: navigate / → reports redirect to /gnusto/; click Projects then wait-for --view ProjectsList caught async nav (landed /gnusto/projects/); wait-for --component honored [label=] property filter; bogus --view timed out loudly. Skills+docs teach act-then-wait-for; mirror regenerated. Single clean commit. Awaiting merge.

#### 2026-07-31T21:46:48Z

Residual from Plane 0.16.1 eval: client-side auth-guard bounce lands AFTER 'navigate' returns, so navigate prints the protected URL with no redirect notice — the shipped client-side-redirect detection (PR #84) doesn't catch the post-return async bounce. Follow-up refinement, not a fresh issue.