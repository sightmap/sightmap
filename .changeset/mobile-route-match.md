---
"@sightmap/sightmap": patch
---

View routes now match slashless page names, such as the name a native app gives the page it is showing, reported as its page URL (`Shop`, `Order Details`). A page name is rooted before matching, so a view routed `/Shop` matches `Shop`. Matching stays case-sensitive. A page name's query string is read by query conditions as a URL's is (`Shop?tab=gift` matches `/Shop?tab=gift`). A view or request route that does not start with `/` is now a `route-not-rooted` error.
