---
id: sightmap-c642.9
title: Corpus rename + shared connect helper + caller-owned lifecycle
status: shorn
type: task
priority: 2
created: '2026-07-24T21:12:34Z'
parent: sightmap-c642
depends_on:
- sightmap-c642.4
---

(1) Rename sightmap.Session -> sightmap.Corpus and thread a single loaded Corpus through a run instead of each command calling sightmap.NewSession(DirLoader(...)) independently (13 do today). (2) Promote dialAddrTab into browser as browser.Connect(addr, tabID) so attaching to an existing session is a one-liner; kill the cmd_browser_query.go anti-pattern (re-parses corpus despite already holding a conn). (3) Fold siteconfig.go (.sightmap/config.yaml) and corpusProbeTargets (view URLs) into sightmap/corpus. Browser process lifecycle already lives in browser/ (Launch/tabs/cdp) — this is the composition + corpus-sharing layer, the primary Subtext-facing API goal. Retire 'Session' nomenclature.

#### 2026-07-25T19:34:36Z

DONE via merge (not rename): sightmap.Corpus absorbed the Session matcher (MatchTree/Components/GlobalComponentNames + query cache); sightmap.Load(dir) is the entrypoint; Session/NewSession/Refresh deleted. browser.Connect added. siteconfig/probeTargets folds deferred to .10. PR #17.