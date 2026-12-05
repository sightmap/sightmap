---
id: sightmap-92b7
title: 'browser get/expect --text: text is cut at ~80-100 chars, so --text and text*= can''t see past a long paragraph or code block'
status: hairy
type: bug
priority: 2
created: '2026-11-24T02:14:57Z'
parent: sightmap-cd4b
tags:
- browser
- plumb-pilot
---

#### 2026-11-24T02:15:20Z

*tracker-design*

Found compiling ~390 census checks for an app with long text (issue descriptions, comments, menus). get/expect report text truncated to ~80-100 chars with an ellipsis, and --text / --prop text*= match only that cut text, so assertions on a code block, a long paragraph or a full menu fell back to eval innerText (16 evals in one ledger area, 3 in another). Want: matching against the full text (keep the display cut for output only), or a --full flag. Rank 1 of the batch: cheapest fix, removes a recurring class of evals.
