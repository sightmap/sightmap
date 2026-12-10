---
id: sightmap-e0f2
title: 'Design: platform-specific definitions (views, components, properties, requests) across environments'
status: hairy
type: feature
priority: 3
created: '2026-12-10T23:24:08Z'
---

Come back to this as a design discussion before building. Today a cross-platform app needs one view per platform with a shared vocabulary kept in step by convention (todo-next: TodoList on web, TodoScreen on iOS), because one name can't be defined per environment and an extract holds only one form (TodoItem.id is data-id on web, part of an accessibility identifier on iOS). Questions: how views, components, properties and requests vary by environment (per-platform alternatives on one definition, or one definition per environment under one name, or overlays); how device and browser pick definitions by the session's environment (app_id, origin; see sightmap-51f6); what Fullstory's sightmap integration needs from it (one corpus across web and native capture). Likely an SEP. Related: sightmap-51f6, sightmap-2ff2, sightkick environments yak.
