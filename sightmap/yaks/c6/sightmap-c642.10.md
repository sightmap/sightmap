---
id: sightmap-c642.10
title: '''Thin the CLI: shared flag/scaffold helpers, cmd files as adapters, regroup'
status: shorn
type: task
priority: 3
created: '2026-07-24T21:12:34Z'
parent: sightmap-c642
depends_on:
- sightmap-c642.5
- sightmap-c642.6
- sightmap-c642.7
- sightmap-c642.8
- sightmap-c642.9
---

Once libs exist: dedup the repeated 'parse flags -> connect browser -> load corpus -> do thing -> print' scaffold into shared helpers (common flag sets: --sightmap-dir/--tab/--url/--wait). Reduce each cmd_*.go to a thin adapter and reorganize files/dispatch around the ratified taxonomy.

#### 2026-07-25T18:43:26Z

Also in scope: add screenshot focus/clip (component_id + expand_pct, harmonized with subtext-live live-view-screenshot); land the browser-use vs authoring CLI grouping (kept flat); apply the deferred Session->Corpus rename fallout at call sites. tab-vs-view naming stays 'tab'.

#### 2026-07-25T19:34:36Z

Also fold into thin-CLI (deferred from .9): loadSiteConfig (.sightmap/config.yaml) into the sightmap pkg, and corpusProbeTargets (view URLs for --all) onto Corpus. cmd_report/cmd_discover still do `loader := DirLoader; loader.Load()` — can simplify to sightmap.Load.

#### 2026-07-25T21:25:51Z

PR (a) opened as #22 (branch refactor/cli-live-scaffold): browser.ConnectOrLaunch + cli.go liveFlags scaffold; refactored snapshot/capture/inspect/gap/suggest/discover/sel-probe; fixed inspect --tab bug. Net -125 lines in cmd files. Remaining: (b) sightmap-pkg folds (SiteConfig->sightmap.LoadConfig, corpusProbeTargets->Corpus.ProbeTargets, DirLoader collapse) — stacks on (a) since it touches snapshot/capture; (c) screenshot focus/clip component_id+expand_pct.

#### 2026-07-25T21:39:00Z

PR (b) opened as #23 (branch refactor/sightmap-pkg-folds): SiteConfig->sightmap.LoadConfig (sightmap/config.go), corpusProbeTargets->Corpus.ProbeTargets (sightmap/probe.go, reuses SnapBasename, single corpus load in --all paths), DirLoader collapse at lint/validate/serve/report. Deleted cmd_probe_urls.go + siteconfig.go, -131 lines. Remaining: (c) screenshot focus/clip component_id+expand_pct — stacks on (b) (touches snapshot).

#### 2026-07-25T21:51:30Z

PR (c) opened as #24 (branch feat/screenshot-clip): browser screenshot --component/--selector/--expand-pct, clips to element box. Added ScreenshotOptions.Clip (viewport px, +scroll->doc coords, captureBeyondViewport). Resolver reuses boundsByComponent/boundsBySelector. Verified live vs bounds on burrito. NOTE for .11: sightmap-browser skill screenshot docs need these flags. With (a)#22 (b)#23 (c)#24 merged, .10 is complete.