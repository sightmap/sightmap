---
id: sightmap-a11e.10
title: capture novelty gate refuses the FIRST baseline on an empty snapshots dir (needs --force)
status: shorn
type: bug
priority: 3
created: '2026-08-18T19:00:00Z'
parent: sightmap-a11e
tags:
- toolset
- capture
---

On a fresh view with an empty `snapshots/` dir, `capture` refused the first
baseline, printing something like "nothing new vs 1 capture(s) in <view> — not
saved" and requiring `--force`. The novelty comparison appears to count the
in-flight capture itself (or an off-by-one), so the very first save — which is
by definition novel — is rejected with a message implying a pre-existing capture
that doesn't exist.

Found: SFDC run-5. Fix: the first capture for a (view, defining-file) with no
prior saved snapshot must always persist without `--force`, and the novelty
message shouldn't claim a nonexistent prior capture.

---
▸ 2026-08-18 FILED upstream: https://github.com/sightmap/sightmap/issues/251

---
▸ 2026-08-21 SHORN — PR #255 (bundled with a11e.3). REPRO/DIAGNOSIS: the

gate is NOT broken. viewset.Gate returns write = force || len(others)==0 ||
IsNovel(), so a truly empty snapshots dir ALWAYS writes the first baseline. The
reported message said "vs 1 capture(s)" — i.e. ComparedTo==1 — so a baseline
already existed; the agent hit a legitimate redundant-SECOND rejection but the
wording ("nothing new vs N … not saved") read like a first baseline was refused.
FIX = message clarity, not gate logic: capture now says "<view> already has N
capture(s); this one adds no new component or interactive slot"; --all summary
says "redundant vs N existing capture(s)". Added viewset.Gate test pinning the
first-write guarantee (empty set writes even a fingerprint-empty capture;
redundant second gated with ComparedTo==1; --force bypasses). Skill reworded to
reinforce "the first capture always writes".
