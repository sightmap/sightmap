---
id: sightmap-87ff
title: Model sightmap requests in the corpus + enrich the network devtools
status: shorn
type: feature
priority: 2
created: '2026-07-25T23:22:32Z'
source: https://github.com/sightmap/sightmap/issues/47
---

The .12 network devtools (console+network collector) capture RAW CDP requests only — they never consult the corpus's requests:, so traffic isn't matched to its sightmap request name/memory the way snapshot annotates components. Worse, the Go Corpus/loader doesn't model requests: at all yet, though the spec fully defines them (spec/v1/schema.md #Request: route, method, name, request Payload, headers, memory; :param->* normalization; 'all matches apply' — request memory applies in the network-trace detail view).

Two layers:
1. Corpus/loader request model (offline, spec-conformance): parse requests: (global + view-scoped, shallow-append merge), method-aware route matching reusing MatchRoute's normalization, expose on Corpus (e.g. RequestsForURL / MatchRequests). Extend lint/validate. This is the missing third pillar of the reference impl (views + components + REQUESTS).
2. Enrich the network devtools: match each captured NetworkEntry against the corpus, attach sightmap name + memory; surface in network list (★ name) and network get (name + request memory + expected payload), analogous to snapshot's component names + component guide. The browser start daemon already loads/compiles the corpus for the extension, so the collector/query layer can enrich there.

Depends on .12 (collector) landing. Layer 1 is independently useful (spec conformance) and could ship first. Note for .11 docs: don't oversell the network tools as sightmap-aware until this lands.

#### 2026-07-26T01:30:58Z

Testing found a related network-devtools limitation to fold in: 'network get' fetches response bodies lazily via CDP Network.getResponseBody, which only works while the resource is still retained — bodies for older requests fail with a raw 500 (Network.getResponseBody error -32000: No resource with given identifier found). Fresh requests extract fine (verified: saved 2449B of app.tsx). Fix direction: have the collector buffer bodies at loadingFinished time (daemon-side) rather than fetching lazily on demand, so 'network get' works for any buffered request. Also: the overlay/extension's own traffic to the sightmap server (port 7891) isn't captured because it's extension-context, not page-context — expected, worth a doc note.

#### 2026-07-26T15:38:01Z

Plane eval (D4a) reconfirms: requests.yaml validates ✓ but does nothing — rawFile has no requests field, it's entirely unimplemented, and 'network list' never names endpoints. Third spec pillar, silently absent.

#### 2026-07-27T03:31:14Z

Plane 0.15.5 eval C17 ranks this the #2 adoption-killer: declared requests produced ZERO annotation in network list AND zero '### Sightmap:' block in network get — 'one third of the spec triad is decorative, silently.' Raise priority when we pick up the next group.

#### 2026-08-10T20:56:22Z

SHORN — reconciling with GH #47, which is CLOSED/COMPLETED (2026-08-04).

Layer 1 (model requests in the corpus) fully landed: `RequestsForURL`
(method-aware route matching), JSON wire tags, stable pre-order — commit b4ddf9a,
plus the Corpus/Matcher split (3ce3be1) it rode alongside. That's the third spec
pillar the earlier notes called "silently absent," now present at the library
level.

Layer 2 (enrich the CLI network devtools — `network list` ★name / `network get`
memory block) did NOT land in code: `RequestsForURL` has zero non-test consumers;
`cmd_devtools.go` is corpus-unaware. #47 was effectively closed at the **library
boundary**, which is the right call — the downstream consumer (subtext/SUBTEXT-480,
GH #160) calls the lib directly and does not need the `sightmap` CLI devtools UI.

Deliberately NOT resurrecting the layer-2 CLI enrichment as its own yak: it's not
on the consumption path and no one is asking for the CLI UI. Revive/regrow this
(or file fresh) only if the CLI devtools UX becomes a priority. The two runtime
halves that ARE on the path (message matching, request-property extraction) live
under umbrella [sightmap-b7e2](/sightmap/yaks/b7/sightmap-b7e2.md).