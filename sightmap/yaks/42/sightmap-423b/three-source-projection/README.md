# Three-source projection, Burrito (SwiftUI) existence proof

Question: can `sightmap device` (no SDK) and lidar (FS SDK) be reduced to the *same* component tree?

Inputs (all Burrito, 5 screens, everything unmasked):
- probe side: `device start --probe` dumps (`../dumps/0N-*.json`): in-process a11y tree (`meta.ax`) with ids, labels, traits, frames.
- lidar side: FS snapshots of a V4-SDK session (`../matrix/D-v4-fs/scan/*.txt`, `lens=full`).

Thesis (the projection both sides publish): a node is a component iff it can be perceived or operated as its own thing:
focusable/tappable, or has its own text/value, or carries an app identifier, or is a named structural container
(tablist, navigation). Everything else is scaffolding; its children are spliced up. The SDK may add nodes the OS hides, never invents roles.

Rules (`project.py: fold`, applied identically to both sides after side-specific normalisation):
R1 id-only wrapper over one node hands over its id | R2 control with only a text child takes the text |
R3 unnamed node over a same-kind child collapses | R4 drop exact duplicate siblings | R5 unnamed list/section is spliced |
R6 id group over a same-label control hands its id | R7 unnamed control over a control collapses | R8 a control's icon is part of it |
R9 unnamed/untexted group is spliced | R10 navigation takes its title from heading; dup nested nav collapses |
R11 leaf group with id+text is text | R12 id group of identical buttons is one button.
Side normalisation: lidar drops UIKit/SwiftUI scaffold by selector class, renames corpus-named roles; probe maps traits->roles, drops scroll bars/dimming views, off-screen and duplicate frames.

Scoring (`score.py`): per screen, multiset of (id, else text) keys in each tree.
