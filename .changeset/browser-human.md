---
"@sightmap/sightmap": minor
---

`sightmap browser click`, `hover`, `fill`, `keys`, `keypress` and `scroll` take `--human` (and `--seed N`) to act like a person:
- the pointer travels to a point inside the target along a curved, eased path timed by Fitts's law, sometimes overshooting on a long move;
- a click pauses on arrival and holds the button;
- a target below the fold is scrolled to in eased flicks rather than one jump;
- typing has a rhythm.

On arrival, a click checks that the control it aimed at is still under the pointer, because a hover can reveal a button there, and moves to another point of the target when it isn't. The session daemon remembers where the pointer was left (`/cursor`), so each command starts from there. Without `--human` nothing changes.
