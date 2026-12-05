---
id: sightmap-78de
title: Derive sightmap components from an A2UI or OpenUI catalog
status: hairy
type: idea
priority: 3
created: '2026-11-12T22:42:11Z'
tags:
- research
---

An A2UI catalog (`catalog.json`, JSON Schema per component, with descriptions) and an OpenUI library (Zod per component, with descriptions) both name every component an agent can generate, with its properties. A sightmap corpus names every component an operating agent can see, with properties. They overlap.

Idea: generate the component half of a corpus from the catalog (names, descriptions, properties), leaving only the selectors (how the renderer draws each one) to author once per renderer, instead of per generated screen. Voyager's corpus already does this by hand ("every generated-reply component" is global).

Open: A2UI renderers are Fullstory's own in the mn repo (agent-ui `A2UIRenderer`, catalogs with `data-component` hooks), so Fullstory's A2UI surfaces may already be matchable. Existing related yak: [fullstory-facd](https://github.com/cowpaths/joel/blob/yaks/fullstory/yaks/fa/fullstory-facd.md). Context: /doks/topics/generative-ui-and-agent-friendly-ui.md.
