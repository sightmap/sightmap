---
id: sightmap-d4b5
title: '''Overlay extension shows 0 components: SW->content-script fetch-sightmap round-trip'
status: shorn
type: bug
priority: 1
created: '2026-08-19T15:48:23Z'
tags:
- extension
- overlay
- mv3
---

The Sightmap Overlay extension renders no components on pages whose corpus is served fine by the sightmap HTTP server. `sightmap snapshot` (CDP, in-process, reads corpus from disk) is unaffected and correct.

## Reproduced on the burrito Potemkin app (potemkin/village/burrito)
Server on :7891 serves the full corpus (18 globals + 10 view components) reliably.

## Evidence (single correlated page load, captured via CDP)
- SW Network layer: the extension service worker FETCHES `/sightmap` and RECEIVES `globals=18` (4428B) at load time.
- Same load, content script logs: `[sightmap] loaded 0 components from potemkin vNNN` (twice).
So the SW gets 18 but the content script parses 0 -> the corpus is lost in the `chrome.runtime.sendMessage("fetch-sightmap")` round-trip between background.js and content.js. Only `data.site` and `data.version` survive; `data.corpus` arrives empty.

Corroborating:
- Direct `fetch(:7891/sightmap)` from the page, the SW, and a REPLICATED discoverServer() all return 18.
- Invoking `chrome.runtime.sendMessage({type:"fetch-sightmap"})` MANUALLY from the content-script context (warm SW) returns 18. The failure shows up on the content script`s own init-time fetch, deterministically now.
- Server always returns 18 (curl cold-start tight-poll never caught an empty window; no cache headers; identical for ext-origin/gzip).

## Why it STICKS (turns a hiccup into a permanent empty overlay)
`version` is a per-server-instance start timestamp (constant within a run), and `pollVersion` only refetches when the version CHANGES. So once the content script caches an empty corpus, it never refetches for that page. An open side panel keeps the MV3 SW alive continuously, so nothing resets; hard-refresh and extension-reload do NOT recover it.

## Proposed fixes
1. PRIMARY: on http-origin apps the content script does not need the SW proxy at all (no mixed-content block) — fetch `http://localhost:PORT/sightmap` DIRECTLY from content.js. Eliminates the flaky MV3 message round-trip that is dropping the payload. Keep the SW proxy only as an https fallback, and harden it.
2. Treat a 0-component / empty-corpus result as "not loaded" and keep retrying, instead of caching it. Do not gate the first successful load on version change.
3. Derive corpus `version` from content/mtime (not start time) so any change (incl. empty->loaded) bumps the version and clients refetch.

## Files
- go/cmd/sightmap/extension/content.js (bgFetch, fetchSightmap, pollVersion)
- go/cmd/sightmap/extension/background.js (fetch-sightmap handler, getServer/discoverServer)
- server /sightmap version derivation (go side)

## Related (separate, lower priority)
Extension server discovery is corpus-blind: discoverServer() probes 7891-7900 and takes the first responder with no check it serves THIS corpus; and browser start can leak detached daemons on abnormal exit, filling the port range. That caused an earlier "overlay shows another app`s components" symptom.

#### 2026-08-19T15:51:17Z

Further investigation (burrito, warm session, server serving 18 the whole time):
- Correlated single-load capture: SW /sightmap fetch RECEIVES globals=18 (4428B) while the content script logs "loaded 0" on the SAME load -> payload lost across the fetch-sightmap message boundary at content-script INIT time. Confirmed deterministic (fresh navigations reproduce it every time now).
- Ruled OUT: server race (curl cold tight-poll never saw 0), HTTP cache (no cache headers; no-store also 18), request origin/gzip, side-panel concurrency (closed the panel, lone content-script fetch still got 0), foreign-corpus discovery (only :7891 up post-cleanup; hint=7891), content-script non-injection (#__sightmap-overlay present).
- Manual `chrome.runtime.sendMessage({type:"fetch-sightmap"})` from the content-script context (warm SW) returns 18; only the init-time content-script fetch (cold/just-woken SW) gets 0. Points at an MV3 cold-SW async-sendResponse delivery quirk.
- Sticks permanently because version is constant per server instance (pollVersion never refetches) AND an open side panel keeps the SW alive so nothing resets -> hard-refresh + extension-reload do NOT recover.
- No config-only workaround. For the burrito talk this is not blocking: `sightmap snapshot` (CDP, in-process) produces the semantic component tree artifact correctly; `sightmap browser screenshot --component "MenuCard[...]"` clips via server-side matching, not the extension overlay.
NEXT: implement fix #1 (content.js fetch localhost directly on http origins, SW proxy only as https fallback) + fix #2 (retry while globals==0). Test by launching with --extensions pointing at go/cmd/sightmap/extension source dir (no rebuild needed).

#### 2026-08-20T00:41:11Z

FIXED + verified. Implemented fix #1 (direct fetch) and #2 (retry-while-empty) in go/cmd/sightmap/extension/content.js:
- Added discoverDirect()/pingServer() + fetchSightmapData()/fetchVersionValue(): content script fetches http://localhost:PORT/sightmap DIRECTLY (host_permissions grants localhost:*, server sends ACAO:*), using the SW proxy (bgFetch) only as an https mixed-content fallback.
- fetchSightmap() now treats total==0 as "not loaded": does not cache it or set state.version; pollVersion refetches while !state.globals.length. Kills the permanent-empty-overlay stick.
- Bumped extension manifest 0.1.18 -> 0.1.19; added changeset .changeset/overlay-direct-fetch.md (@sightmap/sightmap patch).
Verified live against burrito with --extensions pointed at the source dir (no rebuild): content script now logs "loaded 28 components" (was 0); hovering a MenuCard renders 3 overlay boxes + tooltip [MenuGrid] > [MenuCard] itemName="Classic Burrito" price="$10.95". prettier --check clean; go test ./cmd/sightmap (Extension/Manifest/Snapshot) passes. Remaining hardening (content-derived version, corpus-blind discovery, daemon leaks) split into a new lower-priority yak. NOT committed (left for review).