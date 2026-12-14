---
id: sightmap-8dc2
title: Observe mid-interaction state (drag in progress)
status: shaving
type: feature
priority: 2
created: '2026-11-16T21:48:50Z'
parent: sightmap-cd4b
tags:
- browser
- agent-pilot
source: https://github.com/sightmap/sightmap/issues/599
prs:
- https://github.com/sightmap/sightmap/pull/608
---

J4 step 5 checks what shows DURING a drag (hint 'Ordered by priority', column highlight, no drop line). The only way was to background 'browser drag --steps 80' and race an eval against it. Want drag --hold-ms N (pause before release, so snapshot/screenshot can run), or a --snapshot-before-release / --screenshot-mid flag.

#### 2026-12-03T23:56:31Z

*agent*

~12 checks need the pointer held mid-drag: `drag --hold` then `drag --release`, with expect in between.

#### 2026-12-07T21:41:55Z

*delta:sightmap*

Implemented on branch browser-verification-verbs (local only): drag --hold / drag --release; held pointer persists across CDP connections (verified), held point recorded on the page. See BRANCH-NOTES.md.

#### 2026-12-07T21:46:58Z

*delta:sightmap*

Final commit on branch browser-verification-verbs (local remote only, no PR): 97426f0f. Changeset browser-drag-hold.md.

#### 2026-12-07T22:06:21Z

*delta:App-Builder Bake-Off · kind: move · from: hairy · to: shaving · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAFwLw5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-12-11T00:06:02Z

*signals-design*

PR #608 opened (browser-verbs/drag-hold), in GitHub stack #613 on origin/main 6be51408. Needs Joel's approving review; not merged.

#### 2026-12-14T22:49:24Z

*herd-cd4b-review*

Claim (herd-cd4b-review): worker stack-fb-1 addresses Clint's and Indent's review feedback on PR #608 as a follow-up commit on its branch, restacked with gh stack. Scope and decisions are in the sightmap-cd4b batch note. Evidence: gofmt, go test ./..., skills drift check, plus the new CI-run unit tests named in the brief. The herd shears after merge.
