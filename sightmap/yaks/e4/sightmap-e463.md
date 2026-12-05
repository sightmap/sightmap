---
id: sightmap-e463
title: Re-add opt-in CDP attach (degraded mode) for externally-launched/remote browsers
status: shorn
type: feature
priority: 3
created: '2026-07-27T13:55:38Z'
depends_on:
- sightmap-85a4
tags:
- browser
- daemon
- cdp
source: https://github.com/sightmap/sightmap/issues/70
---

We removed attach-to-existing-Chrome/CDP when the daemon took ownership of the browser launch. Rationale (recap): owned-launch is the only way to guarantee the sightmap EXTENSION is loaded (--load-extension can't be applied post-launch; powers overlay + serve bridge + port injection), a COMPLETE console/network collector (attached before the first navigation), an isolated per-corpus profile, and one launch config (no behavior matrix). Note the collector MOTIVATED a daemon but did not require ownership — CDP can attach either way; and --no-sandbox is purely a launch-time concern that disappears in attach mode (external launcher's problem). This yak re-adds attach as an opt-in DEGRADED mode: --attach host:port / --cdp-url, no extension features, collector complete only from attach onward, caller owns lifecycle/profile/tabs, sandbox flags external. Best done as part of / after the daemon RPC protocol (see [sightmap-85a4](/sightmap/yaks/85/sightmap-85a4.md)): once the daemon owns a first-class RPC surface and the collector, 'attach the daemon collector to an external CDP endpoint' is a small addition rather than a per-command special case. Not scheduled; captured for future reference. Public: sightmap/sightmap#70.

---
▸ 2026-08-14 IMPLEMENTED (basic) — PR #216 (feat/browser-attach, standalone off main).

`browser start --attach host:port` attaches the daemon (devtools server + collector)
to a caller-launched Chrome. Turned out MUCH cheaper than the yak's "do it after
85a4" framing implied: the collector already speaks pure CDP-attach (NewCollector(addr)),
so the launch-coupled surface was a small, isolated slice. No 85a4 dependency needed —
the current daemon shape already had the seam.

Shape: startDevtoolsServer helper (shared with owned path) + runAttachedSession
(skips launch/profile/extension/sandbox). SessionInfo.Attached=true, PID=daemon's
own pid; stop DETACHES (never kills) an attached session. Best-effort ext injection
moved off the main path so a missing extension can't delay readiness/stop.

Drive-by: fixed a latent Collector.Stop() deadlock attach surfaced — it cancelled
drain ctxs AFTER wg.Wait(), only ever returning because the owned path kills Chrome
first. Now cancels before waiting + blocks new attachments during teardown. Regression
test added. (This is a real fix for ANY consumer that Stops a collector with the
browser still alive.)

E2E-verified headless: attach → live console(+exception match)/network(+identity
match) → graceful stop leaves Chrome running. Confirmed the inherent cost: pre-attach
history is lost (page-load fetch beats the 2s tab-poll; console replays, network doesn't).

Extension deliberately set aside (Joel installs manually); overlay/serve-bridge +
InjectExtensionServerPort remain the fragile seam (extension-ID mismatch) — NOT
addressed here. That + non-localhost CDP endpoints + WebSocket-in-collector are the
residual if we harden this beyond "basic".

---
▸ 2026-08-18T15:13:13Z

Shorn: opt-in --attach degraded mode shipped in PR #216 (merged, on main). Turned out cheaper than the '85a4 first' framing (collector already spoke CDP-attach). Issue #70 satisfied at its stated degraded-mode scope; residual hardening (non-localhost CDP, WebSocket, extension overlay) is out of #70's scope. Closing #70.
