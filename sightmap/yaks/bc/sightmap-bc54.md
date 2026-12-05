---
id: sightmap-bc54
title: 'browser: persistent script injection (inject --persist via CDP addScriptToEvaluateOnNewDocument)'
status: shorn
type: task
priority: 2
created: '2026-09-02T21:42:02Z'
tags:
- browser
- github
source: https://github.com/sightmap/sightmap/issues/309
---

sightmap browser has 'eval' (runs JS once in the current document) but no PERSISTENT inject. Add 'inject --file X [--persist]' (or 'add-script') backed by CDP Page.addScriptToEvaluateOnNewDocument, so a script auto-injects on every new document and survives navigations. Motivation: sightkick is retiring its MV3 injector and driving generated WebMCP scripts by eval-injecting its runtime bundle + IR (window.__sightkick.load(ir)); with plain eval that must be re-run after each multi-page navigation. A persistent inject removes that friction and is generally useful for polyfills/overlays. Filed from the sightkick side (user will action on another thread).

#### 2026-09-02T22:04:38Z

Implemented. New 'browser inject' command: inject [--file PATH | <script>] [--persist], plus --list and --remove ID. Persistence is daemon-backed: the Collector (the session-lifetime CDP owner) holds a script registry and re-applies each via Page.addScriptToEvaluateOnNewDocument on every tab attach, so scripts survive navigations AND new tabs — an ephemeral per-command connection can't persist one (scripts drop on client disconnect), which is why registration lives on the collector, reached over the daemon HTTP server (POST/GET/DELETE /inject). --persist also evals once in the current doc (addScript only affects future docs). Files: go/browser/collector.go (registry + attachTab hook + CDP helpers), go/cmd/sightmap/cmd_devtools_server.go (/inject endpoint), go/cmd/sightmap/cmd_browser_inject.go (CLI), cmd_browser.go (dispatch+usage). Tests: TestCollector_PersistentScripts (recording CDP fake, -race clean). Docs: browser skill row + docs/cli/browser.mdx section, embedded skills regenerated. Changeset added (minor). go build/test green. NOT yet committed / PR opened — pending upstream issue+PR (generic framing, no sightkick).

#### 2026-09-02T22:09:21Z

Shipped: issue #309, PR #310 (branch feat/browser-inject-persist). Commit 2ba8bcc (signed off). Local-only herd — code committed without yak files/IDs; upstream framed generically (no sightkick).