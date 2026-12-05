---
id: sightmap-f6fc
title: Offline matcher ignores non-standard attributes (value on <li>), causing divergence + offline-blind attr=
status: shorn
type: bug
priority: 3
created: '2026-09-01T22:44:45Z'
parent: sightmap-5a89
---

The offline node model doesn't capture non-standard attributes like value on <li> (react-aria airport options: <li role=option value=JFK>). So [value=JFK] and 'extract: attr=value' are offline-blind (sel-probe shows live/offline divergence; the property renders empty in snapshot) even though live/sightkick see it fine. Capture more attributes offline, or warn when attr= targets an attribute the offline model didn't capture.

#### 2026-09-02T02:52:12Z

DONE. probe.js now captures the full attribute set per element (skipping data-sightmap-* and framework-internal _-scoping attrs like Angular _nghost/_ngcontent); ProbeComponent.Attributes carries them; BuildTree/elementFor overlays onto Element.Attrs. Non-standard attrs (value on role=option li) now match offline. Live: 406 meaningful non-curated attrs captured (was 617 pre-filter), 0 leading-underscore; newly-visible hooks incl jbbutton/formcontrolname/jbinput. The 'warn on uncaptured attr' alternative is obviated. Unit test added; suite+vet green. Shipped GH #300 -> PR #301 (branch offline-attr-capture, stacked on #299), changeset minor.