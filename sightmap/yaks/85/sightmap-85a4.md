---
id: sightmap-85a4
title: Route all browser commands through the daemon (single-owner RPC protocol)
status: hairy
type: idea
priority: 3
created: '2026-07-25T22:55:10Z'
---

North star (from the .12 side-quest studying lidar's live tools). Today most CLI commands open their OWN CDP connection straight to Chrome; only the .12 devtools collector lives in the daemon. That split-brain is tolerable now but limits daemon-mediated coordination (multi-agent tab ownership, throttling, serialization, a future MCP front-end).

Target: the browser start daemon OWNS the CDP connection(s); the CLI and any future MCP surface are THIN FRONT-ENDS over one small, curated daemon protocol -- high-level ops (navigate/observe/click/fill/bounds/console/network/...), NOT a CDP forwarder. This is exactly lidar's model (fs/services/lidar/internal/mcp/live: LiveTools singleton -> LiveConn -> LiveView -> CDP; tools are a curated protocol, agent never speaks CDP directly).

Why it's tractable for us: the .5-.10 subsystem extraction means the CLI and the daemon call the SAME library ops (observe.Page, coverage, browser actions, viewset, ...) -- only the transport differs. So the migration is 'move the library-op invocation into the daemon process behind a thin RPC', not a redesign. Same libraries are what let Subtext/lidar reuse this code; expect to find MORE shareable code between public sightmap and internal lidar as we dig in.

Reference: lidar DESIGN.md + view.go setupListeners (per-tab console/network ring buffers, exceptions folded into console, lazy response bodies via retained handle). Start the daemon protocol from .12's REST-ish query surface (/devtools/console, /devtools/network) and grow a POST /rpc {method,params} envelope when actions migrate.

Deferred: do NOT attempt in .12. Own effort once .11/.12 land and the daemon is proven.
