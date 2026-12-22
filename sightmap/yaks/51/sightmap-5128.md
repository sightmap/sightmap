---
id: sightmap-5128
title: 'No YAML editing path for corpus files: an agent installed PyYAML in a venv to edit .sightmap/*.yaml'
status: hairy
type: feature
priority: 3
created: '2026-11-18T01:28:02Z'
tags:
- authoring
- agent-pilot
---

Test-pilot light run s-1 (2026-11-17): to restructure its corpus (move components between views, add a route-root component and memory lines to two views) the agent created a venv, pip-installed PyYAML and wrote Python load/modify/dump scripts, which also reformats the files. Hand edits through heredocs worked for new files but not for structural edits. A small `sightmap corpus add|move|set` (or `sightmap edit`) that edits a corpus entry in place, keeping comments and order, would remove the detour; at least the authoring skill could say how to make structural edits.

#### 2026-11-21T16:50:33Z

*Joel Webber*

This is an interesting one -- I had broadly assumed we had covered most of these yaml editing cases. But apparently not -- so let's use this opportunity to do a comprehensive review of the surgical editing tools, and work carefully to avoid gaps that cause this kind of nasty workaround.

#### 2026-12-22T21:52:36Z

*yak-tidy-2212*

Moved out of [sightmap-cd4b](/sightmap/yaks/cd/sightmap-cd4b.md) (browser gaps): this is a spec/authoring/coverage concern.
