---
id: sightmap-9811
title: Subject vs context, set-valued multi-match
status: hairy
type: task
priority: 2
created: '2026-08-21T22:07:39Z'
parent: sightmap-ba02
tags:
- design
- signals
---

Split names by ROLE not TYPE. Subject = what the signal is about (one object-type per kind, by substrate: click->component, network->request, exception->message); set-valued because one node matches ProductCard AND StarredProductCard, and subtype-via-name-set (DocsView superset ProductReturnView) is a useful modeling primitive. Context = ambient view/origin present on every signal. Keeping subject and context as distinct roles is what avoids type-tagging a flat Names bag. Needs per-input negation on the name set (has DocsView and not has ProductReturnView).
