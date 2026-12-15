---
id: sightmap-73d1
title: 'browser: read the clipboard in run scripts'
status: shorn
type: task
priority: 3
created: '2026-12-03T23:56:57Z'
parent: sightmap-cd4b
tags:
- agent-pilot
source: https://github.com/sightmap/sightmap/issues/598
prs:
- https://github.com/sightmap/sightmap/pull/607
---

Want `expect --clipboard TEXT` (grant clipboard-read in the session). ~6 checks (Copy link, Copy ID) stub navigator.clipboard through eval.

#### 2026-12-07T21:38:21Z

*delta:sightmap*

Implemented on branch browser-verification-verbs (local only): expect --clipboard TEXT, get clipboard, via Browser.grantPermissions + readText. See BRANCH-NOTES.md.

#### 2026-12-07T21:46:57Z

*delta:sightmap*

Final commit on branch browser-verification-verbs (local remote only, no PR): 7922083c. Changeset browser-expect-clipboard.md.

#### 2026-12-07T22:06:15Z

*delta:App-Builder Bake-Off · kind: move · from: hairy · to: shaving · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAFwLw5IBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-12-11T00:06:01Z

*signals-design*

PR #607 opened (browser-verbs/clipboard), in GitHub stack #613 on origin/main 6be51408. Needs Joel's approving review; not merged.

#### 2026-12-14T22:49:23Z

*herd-cd4b-review*

Claim (herd-cd4b-review): worker stack-fb-1 addresses Clint's and Indent's review feedback on PR #607 as a follow-up commit on its branch, restacked with gh stack. Scope and decisions are in the sightmap-cd4b batch note. Evidence: gofmt, go test ./..., skills drift check, plus the new CI-run unit tests named in the brief. The herd shears after merge.

#### 2026-12-14T23:18:15Z

*stack-fb-1*

Milestone: #607 follow-up committed as ccc9b6f5 on `browser-verbs/clipboard` (not yet pushed).

Done: `Browser.setPermission` for `clipboard-read` and `clipboard-write` (descriptor names confirmed by `TestReadClipboard_Chrome` and `TestClipboardRealPage` against real Chrome), grant plus focus emulation once per command (`PrepareClipboard`, then `ReadClipboardText` per sample), `clipboardCondition` plus `TestClipboardCondition`, docs/skill suggestions, "machine's clipboard" sentence, `get clipboard` as `{"text": ...}`, `writeFile` moved here from 605.

Decision: `get clipboard --as NAME` is supported (a few lines: `setRunVar` and the usual `NAME=value` echo) and covered by a `run` script test. Rejected: rejecting `--as` with an error. The raw text is kept, not the JSON line, so `$NAME` is the clipboard text.

Decision: `PrepareClipboard` is exported next to `ReadClipboard` (which still does prepare-then-read for one-shot callers) rather than caching state inside the connection. Rejected: a per-`CDPConn` "prepared" flag, which would hide that a tab moving to another origin needs the grant again.

#### 2026-12-15T00:14:57Z

*herd-cd4b-review*

Herd check: stack-fb-1 pushed ccc9b6f5 on PR #607. At the stack top (36ccfe2e) I re-ran gofmt, go vet, go test ./... and SIGHTMAP_CHROME_E2E=1 go test ./cmd/sightmap ./browser: all pass (the first combined Chrome run hung ./browser to its 600s timeout; three reruns — browser alone, cmd alone, both — passed, so recorded as a flake). Ready to merge with the stack.

#### 2026-12-15T05:13:48Z

*herd-cd4b-review*

Merged as #607 (dde2c7e1) on main, via an atomic squash stack merge after restacking onto main.

#### 2026-12-15T05:13:49Z

*herd-cd4b-review · kind: move · from: shaving · to: shorn · thread: ksQQhHhhFO-CTzugGf4P7DJbOJLOALadIJIBxBCA0aLJyrhJPreUvVwLftHG*

moved: shaving -> shorn

#### 2026-12-15T05:13:49Z

*herd-cd4b-review · kind: change*

`browser expect --clipboard` and `get clipboard` read the real clipboard
