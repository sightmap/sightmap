---
id: sightmap-4f7d
title: 'Aggregated runtime view: dedup the /aura firehose by request-name + extracted property'
status: hairy
type: feature
priority: 3
created: '2026-08-18T21:00:00Z'
tags:
- toolset
- runtime
- aggregation
---

Run-8 (and run-6/7) wished for a higher-leverage runtime question. `network list`
prints 100+ near-identical `POST /aura` lines; the meaningful axis is the
extracted property (e.g. AuraAction.first_action), not the raw path. Ideas:
- A "group by matched request-name + extracted property, with counts" summary
  (like the component [Guide], but for requests/messages) — collapses the firehose
  to "AuraAction × 137 {first_action: getFlexipageInfo×12, getRecord×40, …;
  first_action_state: SUCCESS×135, ERROR×2}".
- A combined "reproduce + observe runtime" that reloads then returns the deduped
  network + console classified against the corpus in one call (three manual passes
  → one).
- Batch sel-probe (agent used shell loops).
On the "aggregated, higher-leverage questions" theme (cf. explain for nodes). This
is the request/message analogue.

---
▸ 2026-08-18 FILED upstream: https://github.com/sightmap/sightmap/issues/253
