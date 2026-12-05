---
id: sightmap-a9f3
title: SEP-0005 — address request URL path/query components in properties
status: hairy
type: feature
priority: 3
created: '2026-08-10T12:00:00Z'
tags:
- spec
source: https://github.com/sightmap/sightmap/issues/187
---

Follow-up from the SEP-0005 review (#171). `source` addresses request/response
bodies and header blocks, but there's no way to extract a value from the request
URL itself — a query-string parameter (`?variant=b`) or a path-segment value
(`/orders/42` → `42`). `route` matches the path structurally and
`status`/`method`/`duration` cover identity, but neither surfaces a query/path
*value* as a named property.

Deferred from v1 and recorded as open question #4 in SEP-0005. Candidate
directions (see the issue): add `req.query` to the `source` enum, and/or surface
`route`'s `:param` captures as addressable properties rather than a `req.path`
source. Grow the `source` enum compatibly when picked up.

Tracked in GH #187.

---
▸ 2026-08-15 CORROBORATED on the live SFDC skill-eval run (twice over). An

authoring sub-agent, extracting request properties from Lightning `/aura` traffic,
hit this exactly: the useful discriminator (the Aura action name) lives in the
request URL's **query string**, but with only `req.body`/`rsp.body`/headers as
sources it had to hack the value out of the URL-encoded `req.body` with a fragile
`pattern` (`ACTION%24([A-Za-z0-9_]+)`), which it flagged as brittle. A `req.query`
(or `req.url`) source would have made it clean. Second independent data point for
adding a URL/query source to the enum.

ADJACENT SIBLING GAP (same run, messages side): message `properties:` are
`source: stack` ONLY — there is no way to extract a substring from the console
MESSAGE TEXT itself (e.g. pull the chart module out of "...stackhbar.js has been
deprecated"). Natural companion to this work: a `source: message` for
MessagePropertyDef, mirroring the request-side URL/query addition. Worth folding
into the same "grow the extraction-source enums" upstream discussion.

Still parked pending a real SFDC pain threshold (Joel's call — not yet urgent);
these two data points strengthen the case when it does bubble up.

---
▸ 2026-08-18T15:13:13Z

Regrow → hairy: not actively being worked. Corroborated twice on the SFDC skill-eval run but explicitly 'parked pending a real SFDC pain threshold' (#187 open). Belongs in the ready backlog, not shaving.
