---
id: sightmap-c642.1
title: '''Machete: delete migrate-* commands, deprecated flags/paths, dump alias, empty'
status: shorn
type: task
priority: 1
created: '2026-07-24T21:12:33Z'
parent: sightmap-c642
---

Pure deletion, no behavior we care about. Do first to shrink the surface before moving code.

Remove:
- Commands + files: cmd_migrate_snapshots.go, cmd_migrate_probe_urls.go, cmd_migrate_visible.go (+ main.go dispatch + usage lines + any docs).
- Deprecated: report --probe-urls flag + probe-urls.yaml fallback path (cmd_probe_urls.go legacy branch + legacy 'views:' alias), gap --visible no-op flag, siteconfig.Visible field, 'browser tabs select' (deprecated in favor of --tab), the hidden 'dump' alias for snapshot.
- Empty go/probe (14 LOC) and go/docs (0 LOC) packages — confirm dead, then delete.

Grep anchors: 'deprecat', 'migrate', 'probe-urls', legacy.

#### 2026-07-24T23:19:49Z

Machete complete. Removed: 3 migrate-* command files (cmd_migrate_snapshots/probe_urls/visible.go) + main.go dispatch/usage; 'dump' alias; 'browser tabs select' subcommand + runTabsSelect; gap --visible no-op; siteconfig.Snapshot.Visible + its readers; --probe-urls flag on report/snapshot/sel-probe and the entire probe-urls.yaml fallback path (probeURLsFile/probeURL/loadProbeURLs/defaultProbeURLsPath/snapBasename, legacy 'views:' alias); corpusProbeTargets signature simplified to (sightmapDir). Kept go/probe (imported by browser/cdp.go) and go/docs (authoring reference markdown) — NOT dead. Docs cleaned: docs/cli/{snapshots,overview,capture,coverage,selectors,interaction}.mdx, docs/authoring/cli.mdx, go/docs/reference/tools.md (removed migrate-snapshots section + probe-urls refs). Left go-* yak tokens for yak .2. Verified: go build/vet/test all green, gofmt clean, help no longer lists removed commands.