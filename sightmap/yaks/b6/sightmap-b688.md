---
id: sightmap-b688
title: 'get/expect: built-in value (a form control''s live value, the spec''s reserved AX fallback)'
status: shorn
type: task
priority: 3
created: '2026-11-26T01:36:25Z'
parent: sightmap-cd4b
tags:
- agent-pilot
source: https://github.com/sightmap/sightmap/issues/596
prs:
- https://github.com/sightmap/sightmap/pull/605
---

#### 2026-11-26T01:36:26Z

*agent*

field() in cmd_browser_state.go offers text, visible, focused and the box, but not value, although the extracted tree carries ComponentNode.Value (a control's live value) and the schema reserves 'value' as the AX-value fallback 'even without a declaration'. A corpus property with from: dom.attr path: value reads the initial attribute, not what the user typed; dom.state has no value. So checks eval input.value (8 checks in one ledger file). Fix: componentState gets Value from n.Value (for a component whose root isn't the control, the first descendant control's value, like focused counts descendants); field() serves it after corpus props; get prints it when non-empty; expect --prop value=... and get --as work. Test on an input, a textarea and a select, and on a wrapper component holding one.

#### 2026-12-03T23:56:29Z

*agent*

Still the largest blocker by count: ~51 checks read an input's value through eval (structured-design schema pass, 2026-12-03).

#### 2026-12-07T20:43:14Z

*delta:sightmap · kind: move · from: hairy · to: shaving · thread: ksQQANpW1ROXRWmVe1i-j6eRDJLOAKVKMpIBxBCA0aLJyrhJPreUvVwLftHG*

moved: hairy -> shaving

#### 2026-12-07T21:12:08Z

*delta:sightmap*

Implemented on branch browser-verification-verbs (local only): see BRANCH-NOTES.md. get/expect read built-in value from the AX value; wrapper reads first control; privacy block/mask withholds. No spec change needed (schema.md already reserves value as the AX fallback).

#### 2026-12-07T21:46:50Z

*delta:sightmap*

Final commit on branch browser-verification-verbs (local remote only, no PR): f0f37bc2. Changeset browser-value.md. No spec change or SEP needed.

#### 2026-12-08T02:15:56Z

*signals-design*

Also hit by sightkick's signal driver on todo-next: an input's value isn't readable via get --props; the app mirrors it into data-value as a workaround.

#### 2026-12-11T00:06:00Z

*signals-design*

PR #605 opened (browser-verbs/value), in GitHub stack #613 on origin/main 6be51408. Needs Joel's approving review; not merged.

#### 2026-12-14T22:49:21Z

*herd-cd4b-review*

Claim (herd-cd4b-review): worker stack-fb-1 addresses Clint's and Indent's review feedback on PR #605 as a follow-up commit on its branch, restacked with gh stack. Scope and decisions are in the sightmap-cd4b batch note. Evidence: gofmt, go test ./..., skills drift check, plus the new CI-run unit tests named in the brief. The herd shears after merge.

#### 2026-12-14T22:59:46Z

*stack-fb-1*

Started #605 follow-up. Stack adopted with `gh stack checkout 612`. Note: `yaks whoami --set` cannot write git config in this sandbox, so every yaks call here uses `YAKS_ACTOR=stack-fb-1`.

Decision: to know whether the matched definition declares `value`, add `ComponentMatch.Declared` (declared property names, set in `resolveComponentProperties`). Rejected: re-deriving it from `Properties` + `Withheld` (cannot see a declared property that is simply absent), and looking the definition up by name through `Matcher.Components` (names are only unique per parent).

#### 2026-12-14T23:09:17Z

*stack-fb-1*

Milestone: #605 follow-up committed as 43c0eacd on `browser-verbs/value` (not yet pushed; restack first).

Done: declared `value` owns the name in `project` and `field` (via `ComponentMatch.Declared`, tested in `match` and in `cmd/sightmap`), password inputs read nothing (`readValue`/`isPassword`, unit and real-Chrome cases), `contenteditable` only for `""`/`true`/`plaintext-only`, capture closes `ro`/`re`, value tests are single tables, docs and skill text applied from Clint's suggestions.

Decision: `writeFile` is not deleted from 605. It is used by the clipboard (#607) and drag-hold (#608) tests, so it moves to #607, where it is first needed. Rejected: leaving it unused in 605 with a note.

Decision: a password input is still the "control" a wrapper finds (so a wrapper does not fall through to a later input), but `readValue` withholds its value. Rejected: excluding password from `isValueControl`, which would make `<label><input type=password><input type=text></label>` read the second input.

Friction: Chrome aborts in `TransformProcessType` under the Relaxed sandbox (mach port registration denied), so real-Chrome tests could not run. Switched this thread to the Unrestricted profile; `TestValueRealPage` and `TestValueWithheldByPrivacy` then pass.

#### 2026-12-15T00:14:56Z

*herd-cd4b-review*

Herd check: stack-fb-1 pushed 43c0eacd on PR #605. At the stack top (36ccfe2e) I re-ran gofmt, go vet, go test ./... and SIGHTMAP_CHROME_E2E=1 go test ./cmd/sightmap ./browser: all pass (the first combined Chrome run hung ./browser to its 600s timeout; three reruns — browser alone, cmd alone, both — passed, so recorded as a flake). Ready to merge with the stack.

#### 2026-12-15T04:51:20Z

*herd-cd4b-review*

Merged as #605 (ed066a11) on main.

#### 2026-12-15T04:51:20Z

*herd-cd4b-review · kind: move · from: shaving · to: shorn · thread: ksQQhHhhFO-CTzugGf4P7DJbOJLOALadIJIBxBCA0aLJyrhJPreUvVwLftHG*

moved: shaving -> shorn

#### 2026-12-15T04:51:20Z

*herd-cd4b-review · kind: change*

browser get/expect read a form control's live value as the built-in `value` (a declared corpus `value` wins; passwords and private controls read nothing)
