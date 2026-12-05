---
id: sightmap-dcc9
title: 'SEP follow-up: views select on declared URL properties (declare, then reference)'
status: hairy
type: feature
priority: 4
created: '2026-11-10T15:36:44Z'
tags:
- github
- spec
- routes
source: https://github.com/sightmap/sightmap/issues/545
---

Follow-up to SEP-0025 (#530), recorded there under *Alternatives considered*.

SEP-0025 lets a route read a raw query key (`/en-us/profile?section=gift-cards`). Sightmap's layering rule is that an owner declares a name before anything else uses it, which URL properties (SEP-0008) follow: a query value becomes a property only through `from: url.query`. The fully layered form keeps routes pure paths and lets a view select only on a **declared** property:

```yaml
urlProperties:                                  # hypothetical corpus-level layer
  - name: section
    extract: { from: url.query, path: section }

views:
  - name: ProfileMenu
    route: /en-us/profile
  - name: GiftCards
    route: /en-us/profile
    when: { section: gift-cards }               # may only name a declared property
  - name: Bad
    route: /en-us/profile
    when: { tab: billing }                      # error: `tab` is not declared
```

Then the declaration is also the retention request, and encoding and case rules live in one place.

**What it needs**
- A corpus-level URL-property layer. Today a view's properties are read from the *matched* URL, so using them to choose the view is circular.
- A specificity rule for `when`, which is not a path segment, and how it combines with path specificity (SEP-0025 sums path and condition scores).
- A migration story from SEP-0025 conditions, if both exist.

Not blocking SEP-0025; worth an SEP if the layering turns out to matter more than keeping the address in one string.
