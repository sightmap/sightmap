---
id: sightmap-0d9b
title: browser fill drops newlines in textareas
status: hairy
type: bug
priority: 2
created: '2026-11-16T22:00:19Z'
parent: sightmap-cd4b
tags:
- browser
- agent-pilot
---

`fill CommentInput 'a\n\n- [ ] b'` left the textarea reading `a- [ ] b`, so the multi-line markdown never reached the app. Found on rubric item 20 (task lists).

**Cause.** `typeText` in `go/browser/actions.go` sends each character as `keyDown{key: ch, text: ch}`. For `\n`, Chrome inserts nothing. A newline should go out the way `keypress Enter` sends it: `key: Enter`, `code: Enter`, `windowsVirtualKeyCode: 13`, `text: "\r"`. `\t` has the same problem.

**What the page sees.** A real typist's newline fires an Enter keydown. That matters for fields where Enter submits or means something else (Enter for a newline vs `⌘Enter` to send). Decide whether `fill` should emit Enter, or use `Input.insertText` for textareas.

**Detection gap.** `verifyFilled` didn't catch this, because `a- [ ] b` isn't "the old value with the new one inserted". For textareas, flag any read-back that differs from the value typed.
