---
id: sightmap-d037
title: 'Request identity: reserve ''path'' beside status, method, duration'
status: hairy
type: task
priority: 3
created: '2026-12-07T22:09:39Z'
parent: sightmap-cd4b
tags:
- plumb-pilot
---

ReservedRequestPropertyNames has status, method and duration. A fault effect like '*[path*=/api/todos][status=500]' needs the request path as identity without a declared property. Also consider message identity (level, text) for MessageDef filters.
