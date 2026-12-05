---
id: sightmap-c642.12
title: Add browser devtools interfaces (console + network) — harmonized
status: shorn
type: feature
priority: 3
created: '2026-07-24T23:07:38Z'
parent: sightmap-c642
depends_on:
- sightmap-c642.10
- sightmap-c642.13
---

Add browser-use devtools commands + subsystem over the CDP connection, harmonized with subtext-live (live-log-*/live-net-*) and chrome-devtools-mcp (list/get patterns, filters, pagination):
- console: list (--level / --type filter, pagination) + get-by-id. Uncaught exceptions are FOLDED IN as an error-level/Runtime.exceptionThrown filter — NOT a separate tool (both siblings fold them).
- network: list (URL + --type/resource-type filter, pagination) + get-by-id, with optional save-body-to-file (chrome-devtools requestFilePath/responseFilePath pattern).
- reuse existing browser eval (== evaluate_script / live-eval-script).
Intentional NON-GOALS for now: performance traces, lighthouse, heap-snapshot family, screencast, extensions (chrome-devtools' profiling/QA mission, not sightmap's). Revisitable later. Land AFTER the refactor on the clean subsystem/command structure. Add docs + skills coverage.

#### 2026-07-25T22:55:23Z

RATIFIED design (post-lidar side-quest):
- Collector lives in browser start daemon: persistent CDP client, Target.setAutoAttach to all session tabs, per-tab bounded RING buffers (~1000 entries each for console + network). Buffer invisible to caller unless it overflows (long burst / client away a while) -> track dropped-count and surface '(N earlier entries dropped)' when wrapped.
- Console: fold uncaught exceptions in as level=exception (Runtime.exceptionThrown); console API via Runtime.consoleAPICalled; browser logs via Log.entryAdded. Entry {Index,Level,Text,+ts,tab}.
- Network: entry {Index,Method,URL,Status,StatusText,ResourceType,+tab} keyed by requestId; response body fetched LAZILY at get-time via Network.getResponseBody on the COLLECTOR connection, capped (~100KB) with save-to-file option (--response-file/--request-file).
- Query surface = first slice of daemon protocol: REST-ish on daemon HTTP server: GET /devtools/console?level=&limit=&tab=, GET /devtools/network?type=&url=&limit=&tab=, GET /devtools/network/{index}/body. Filters+pagination run DAEMON-side; CLI console/network list|get are thin clients. Simple now, maybe indefinitely.
- Multi-tab: entries tagged by tab; --tab filters.
- NON-goals unchanged (no perf/lighthouse/heap/screencast). Full command->daemon migration is OUT (tracked in new top-level yak [sightmap-85a4](/sightmap/yaks/85/sightmap-85a4.md)). Model ref: lidar tools_developer.go + view.go setupListeners.

#### 2026-07-25T23:13:32Z

PR opened as #26 (branch feat/devtools-collector). Collector in browser/collector.go (per-tab CDP client, poll-attach, ring buffers cap 1000, console=consoleAPICalled+exceptionThrown folded, network=req/resp keyed by requestId, lazy bodies via getResponseBody on collector conn). Daemon endpoints /devtools/console|network|network/body (filters daemon-side). CLI console/network list|get thin clients via session ServerPort. Verified E2E vs burrito. Coexistence of collector+per-command conns confirmed empirically. Green.