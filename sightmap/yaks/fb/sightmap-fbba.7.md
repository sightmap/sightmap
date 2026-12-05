---
id: sightmap-fbba.7
title: Delete serve compiledSightmapJSON; serve the Corpus wire directly
status: shorn
type: task
priority: 3
created: '2026-08-03T23:28:57Z'
parent: sightmap-fbba
---

Deferred half of the Corpus/Matcher split. cmd/sightmap serve emits a bespoke compiledSightmapJSON (joined-selector compiledComponent shape). Replace by serving the Corpus JSON wire (globals/views/requests, selectors[] arrays) directly. CAUTION: changes the wire the browser EXTENSION consumes (content/resolver.js expect the compiledComponent shape) -- coordinate extension client + server in lockstep. Low priority until the extension change is scheduled.

---
▸ 2026-08-12 IMPLEMENTED — PR #200 (branch feat/serve-corpus-wire, off main; in review).

Chose the thin envelope {site, version, corpus} over literal ETag-on-headers: the
extension fetches via a background service worker, so header-reading would need
service-worker + CORS-expose churn for no gain (corpus body is already the bare
canonical wire). Deleted compiledComponent/Prop/View/SightmapJSON + normaliseComponent;
loadServedSightmap wraps sightmap.Load. Both servers (serve-sightmap + browser start)
pick it up via the shared function. Extension: content.js normalizeComp joins
selectors[] client-side (resolver.js untouched); background.js count helper updated.
Cache-bust /sightmap/version preserved. E2E verified live (loaded 2 components: 1
global + 1 view component) + served JSON shape. Shear on merge.

---
▸ 2026-08-13 SHORN — landed and released.
