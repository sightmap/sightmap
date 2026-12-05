---
id: sightmap-fe82
title: No-match query errors should suggest what is there
status: hairy
type: feature
priority: 3
created: '2026-11-16T21:48:57Z'
parent: sightmap-cd4b
tags:
- browser
- agent-pilot
---

Wrong-but-close queries cost a round trip each: PickerOption[label=Low] in the command palette (the rows are PaletteItem), FilterChipRemove (it's ChipRemove). On 'no component matches', list the components present in the view with similar names, and for a property miss the values present (pilot-log already notes the missing-properties case).
