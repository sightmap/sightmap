---
id: sightmap-7700
title: 'devtools network: include URL-derived request properties (url.query, :param bindings)'
status: hairy
type: task
priority: 3
created: '2026-12-08T02:15:50Z'
parent: sightmap-cd4b
tags:
- plumb-pilot
---

The daemon's /devtools/network entries carry extracted request properties, but only body/header ones: url.query properties and route :param bindings (e.g. UpdateTodo's id from /api/todos/:id) are missing, so sightkick's signal driver re-derives them from the logged URL. RequestsForRecord should resolve URL properties too.
