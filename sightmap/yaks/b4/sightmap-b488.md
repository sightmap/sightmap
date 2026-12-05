---
id: sightmap-b488
title: '''sightmap export [--url]: emit/push the canonical Corpus wire (replace the'
status: shorn
type: feature
priority: 2
created: '2026-08-12T19:15:11Z'
tags:
- cli
- skills
- wire
- subtext
source: https://github.com/sightmap/sightmap/issues/160
---

Add a 'sightmap export [dir]' CLI command that loads a .sightmap/ corpus and emits the canonical wire bundle — json.Marshal(sightmap.Corpus) ({memory,globals,views,requests,messages}) — to stdout or -o FILE, with an optional --url that POSTs it (Content-Type application/json, NO auth headers; the destination URL carries a single-use nonce as a query param, so the tool needs zero knowledge of the consumer/Subtext). Auto-detect .sightmap/ from cwd upward; skip TLS verify for .test/localhost/127.0.0.1 behind an explicit --insecure that auto-enables for those hosts. Nearly free now that sightmap is a self-contained leaf and Corpus marshals directly.

WHY: replaces skills/subtext-sightmap/collect_and_upload_sightmap.py (fullstorydev/subtext), a hand-rolled SECOND, lossy serializer (flattens views into globals, drops routes/requests, no parentChain). Moving to 'sightmap export' makes the Go loader/flatten the single source of truth, kills the PyYAML/python3 dependency (the sightmap CLI is already a hard prereq of the skills), and shares the exact sightmap.Corpus type with the mn server reader — the two ends cannot drift.

COORDINATION: the live lidar server currently only reads the legacy flat {sightmap,memory}. Land this alongside mn's structured dual-read reader ([fullstory-3704.6.5](https://github.com/cowpaths/joel/blob/yaks/fullstory/yaks/37/fullstory-3704.6.5.md) / SUBTEXT-480 PR-B) rather than shipping a --format flat shim. Optional composable primitive 'sightmap push URL [FILE]' (POST stdin/file) if we want a generic push; keep the transport in one shared helper. Naming: fits the verb taxonomy; do NOT resurrect 'dump' (c642.1 deletes that alias).

---
▸ 2026-08-12 PR #203 up (feat/sightmap-export, off main). Implements `sightmap

export [dir]` (stdout / -o FILE / --url POST) + companion `sightmap push URL
[FILE]`, sharing one postJSON transport (application/json, NO auth headers,
local-host TLS skip incl. --insecure). Emits bare json.Marshal(sightmap.Corpus)
— the {memory,globals,views,requests,messages} canonical wire, byte-shared with
the server reader — NOT the serve {site,version,corpus} envelope (that's
transport metadata for the extension's cache-bust poll; an upload doesn't need
it). Upward .sightmap/ discovery mirrors the Python find_sightmap_root. Full
end-to-end tests via real loader + httptest (asserts no Authorization header,
and that views/requests/props/messages survive — the lossy bits). Chose to
INCLUDE `push` (yak's "optional composable primitive") since it's the second
caller that validates the shared-transport factoring, ~15 LOC. Shear on merge.
COORDINATION unchanged: mn structured dual-read reader lands alongside; no
--format flat shim shipped here.

---
▸ 2026-08-13 SHORN — landed and released.
