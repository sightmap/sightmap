---
id: sightmap-a32d
title: 'device console entries are not classified against messages: (no matches or props), network entries are'
status: hairy
type: task
priority: 3
created: '2026-12-09T22:58:44Z'
parent: sightmap-cd4b
tags:
- device
- agent-pilot
---

Found building a device backend for sightkick signals (sightkick-084c), main@4d397623.

`device network list --json` entries carry `matches` and `props` from the corpus requests:. `device console list --json` entries carry level, source, subsystem, category, message and a local-time string, but no `matches` / `props`, so a corpus `messages:` entry (`name`, `level`, `message`, `properties`) cannot be used to recognize an app log line. `browser console` returns both. A consumer has to restate the messages matching rules itself. The timestamp is `2026-12-09 17:44:00.249090-0500`, network is RFC 3339 UTC with durationMs, so lining a log line up with the request it followed needs two parsers.

Wanted: classify console entries against `messages:` exactly as network entries are against `requests:` (matches, props), and emit one timestamp form.
