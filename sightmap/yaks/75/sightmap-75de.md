---
id: sightmap-75de
title: 'A property index: component/request name -> declared property names'
status: hairy
type: task
priority: 3
created: '2026-12-07T22:09:40Z'
parent: sightmap-cd4b
tags:
- plumb-pilot
---

Consumers that resolve queries statically (sightkick's signal lint) need each component's and request's declared property names, including those bound by routes; there's no index, so sightkick builds one by walking the flattened corpus. A Corpus method returning it would keep consumers from restating flattening rules.
