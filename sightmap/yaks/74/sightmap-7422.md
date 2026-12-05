---
id: sightmap-7422
title: browser navigate always waits 2 s for a client-side redirect, even when none comes
status: shorn
type: task
priority: 3
created: '2026-11-21T17:45:15Z'
parent: sightmap-cd4b
tags:
- plumb-pilot
prs:
- https://github.com/sightmap/sightmap/pull/564
---

#### 2026-11-21T17:45:16Z

*tracker-design*

Measured: navigate takes 2.2-2.8 s on a local SPA whose settle is 0.3-0.5 s; reads (get/expect/eval) take 20-170 ms. runNavigate (cmd_browser.go) calls AwaitNavigation(ctx, conn, 2*time.Second) after load to catch an SPA redirect, and with no redirect it runs out the full 2 s. In a batch of compiled checks (316 navigates) that is ~10 of ~14 minutes per build. Options: end the wait when --settle's quiet period ends with no navigation, or when the URL is stable for N ms; or make the redirect wait opt-in/shorter. Found by the census pre-pass (potemkin-816a).

#### 2026-11-21T20:17:00Z

*tracker-design · kind: move · from: hairy · to: shaving · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAHRPMpIBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-11-21T20:17:01Z

*tracker-design*

Fixed on branch navigate-redirect-wait (56a92b4, stacked on browser-state-verbs / PR #560; pushed to origin and local, no PR yet; to land after the census work settles). Measured on a Potemkin app: navigate 2.9 s -> 0.6 s combined with potemkin 21a48bc (Potemkin's own SW update wait was ~1.6 s of it). Chrome test TestAwaitNavigationUntil_Chrome.

#### 2026-11-24T17:52:02Z

*Joel Webber · kind: move · from: shaving · to: hairy*

moved: shaving -> hairy

#### 2026-11-24T18:15:53Z

*tracker-design*

Implemented, in review: PR #564 (stack #567, branch browser-fixes, commit 96c6874). Shear when it merges.

#### 2026-11-24T18:15:54Z

*tracker-design · kind: move · from: hairy · to: shaving · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAHRPMpIBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-11-24T18:41:17Z

*tracker-design*

In review as [sightmap#564](https://github.com/sightmap/sightmap/pull/564) (stack [#567](https://github.com/sightmap/sightmap/pull/564)); shears when it merges.

#### 2026-12-03T05:45:34Z

*Joel Webber · kind: move · from: shaving · to: shorn*

moved: shaving -> shorn

#### 2026-12-03T05:45:34Z

*Joel Webber · kind: change*

Merged
