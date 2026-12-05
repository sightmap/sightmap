---
id: sightmap-9479
title: 'SEP follow-up: what a matcher returns when a URL lost a query key its routes need'
status: hairy
type: feature
priority: 3
created: '2026-11-10T15:36:43Z'
tags:
- github
- spec
- routes
source: https://github.com/sightmap/sightmap/issues/544
---

Follow-up to SEP-0025 (#530), raised in its review.

SEP-0025 makes a route condition a retention request: a consumer that scrubs captured URLs SHOULD keep the query keys a corpus's routes name, and SHOULD surface the case where it dropped one anyway. It does not say what a matcher does with a URL that lost such a key.

```yaml
views:
  - name: ProfileMenu
    route: /en-us/profile
  - name: GiftCards
    route: /en-us/profile?section=gift-cards
```

```
captured: /en-us/profile?section=gift-cards
scrubbed: /en-us/profile        -> ViewForURL returns ProfileMenu
```

Falling back to the bare-path view is what happens today, and it hides the loss: the session reads as `ProfileMenu` and nothing says a more specific view might have applied.

**Questions for an SEP**
- How does a consumer tell a matcher which keys were removed? (A list of scrubbed keys passed alongside the URL, or a marker value such as `section=<redacted>`.)
- What does resolution return then: the bare-path view with a flag, an "unresolvable" result, or the set of views the URL could have matched (as `TiedViews` does for declaration-order ties)?
- Do URL properties (SEP-0008) bound from a scrubbed key report "withheld" rather than "absent", the way `privacy` withholds component properties?

Not blocking SEP-0025.
