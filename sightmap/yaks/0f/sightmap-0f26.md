---
id: sightmap-0f26
title: browser get --count errors on a page where nothing matches, instead of printing 0
status: hairy
type: task
priority: 3
created: '2026-12-09T05:33:56Z'
parent: sightmap-cd4b
tags:
- browser
---

Found building a gallery decomposition check for a Potemkin app (potemkin-9fd9). 'sightmap browser get Q --count' exits non-zero with 'resolve query: no sightmap components matched the page (need a corpus in .sightmap)' when Q matches nothing, and also when the page matches no corpus component at all (e.g. /gallery.html, which no view's route covers). A check asking how many TodoItem are on the page cannot tell zero from a page the corpus does not describe. Workaround: sightkick's CLIBackend.Get treats the failure as an empty list; my check evals document.querySelectorAll with selectors read from 'sightmap export'. Wanted: --count prints 0 (exit 0) for a valid query with no match, and a page outside every view still resolves component queries.
