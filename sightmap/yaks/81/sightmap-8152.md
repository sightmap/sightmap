---
id: sightmap-8152
title: Export route-parameter names for views and requests
status: hairy
type: task
priority: 3
created: '2026-12-07T22:09:38Z'
parent: sightmap-cd4b
tags:
- plumb-pilot
---

A route ':param' binds as a property, but the library's routeParams is unexported, so sightkick restates its regex to resolve 'UpdateTodo[id=$id]' (generator/internal/signals/corpus.go). Export it (or a ComponentDef/RequestDef method listing bound names).
