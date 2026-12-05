---
id: sightmap-5e77
title: Authoring/browser skill update for the runtime spec additions + view-route-generality
status: shorn
type: feature
priority: 2
created: '2026-08-15T17:30:00Z'
tags:
- authoring
- skill
- skill-evaluation
source: https://github.com/sightmap/sightmap/issues/222
---

Umbrella for updating the canonical `skills/sightmap-authoring` +
`skills/sightmap-browser` to cover the runtime spec additions (SEP-0005 request
`properties:`, SEP-0006 `messages:` + stack extraction) and to close authoring-
MODEL gaps surfaced by the SFDC from-scratch run (2026-08-15).

The empirical finding driving this: the authoring skill has ZERO vocabulary for
`requests:`, `messages:`, or request/message `properties:` (grep count 0), and the
browser skill frames `console`/`network` as ad-hoc debugging streams rather than
corpus-matched entities with `[match]`/`[--]` slots and extracted `{name=value}`.
So an author following the skill produces components+views only and never reaches
the runtime constructs we shipped.

Method: exercise each construct LIVE on salesforce.com against the full-stack
binary (main + #211 capture + #212 devtools annotation + #216 attach) first, then
write the skill sections from verified tool output — not from memory.

After landing: re-vendor the updated skills into the subtext plugin bundle and
bump the `@sightmap/sightmap` pin (per subtext/AGENTS.md).

Children (all SKILL work — landed/landing in #223):
- 5e77.1 — authoring skill: `requests:` + request `properties:` sections
- 5e77.2 — browser skill: reframe console/network as corpus-matched entities; add `messages:`
- 5e77.3 — view-route generality (SKILL guidance only; the tooling half is a11e.8)
- 5e77.4 — wire runtime-entity authoring into the phase loop + done-checklist
- 5e77.8 — authoring skill command-reference doc fixes (was a11e.4)

---
▸ 2026-08-16 REFRAMED as purely the SKILLS herd (source #222 / PR #223). Toolset

gaps that had accreted here moved to the a11e toolset herd: 5e77.5→a11e.6 (CLI
flags), 5e77.7→a11e.7 (multi-coverage), and 5e77.3's tooling half→a11e.8. 5e77.6
(shadow extraction) slaughtered — subsumed by 9c0f/#225. Pulled in a11e.4 (skill-
doc) as 5e77.8.

---
▸ 2026-08-15 DRAFTS LANDED (in the canonical `skills/` working tree, not yet

re-vendored). Every example is grounded in verified live SFDC output on the
full-stack binary:
- 5e77.1 — authoring: new "## Requests and messages" section (`requests:` +
  request `properties:` with the real `AuraAction`/`actions.0.state` example incl.
  the 200-OK-`ERROR` case; `messages:` + `source: stack` message properties).
  a11e.4 doc fixes applied at BOTH `sel-probe` occurrences + the `gap --visible`
  → `--include-hidden` line.
- 5e77.2 — browser: "## Console & network" reframed as the runtime view of the
  corpus (`[Match]`/`[--]` slot + trailing `{name=value}`, `messages:`, the
  observe-only "reproduce the traffic" note, `--url` substring caveat, SPA
  `wait-for --load` caveat).
- 5e77.3 — skill half done: "Keep routes specific" note in Phase 1 Step 1a
  (catch-all is a smell; `discover`'s green ✓ mis-reports). Tooling half (a
  coverage/discover signal for over-general routes) still open here.

Verification sliver: message *stack-property* rendering is code-verified
(annotateConsole collects `e.Props`) but not yet live-triggered on SFDC (no
exception with a matching message def fired). Request properties, request/message
identity, and component matching are all live-verified.

NEXT: local skill test — refresh `~/.agents/skills` from canonical (installed
copies are stale, Jul 28) and re-run a fresh authoring sub-agent to see whether
the updated skills now lead to requests/messages/route-refinement. Then
re-vendor into the subtext bundle + bump the pin.

---
▸ 2026-08-15 RE-TEST DONE (installed skills refreshed from canonical; fresh

sub-agent from the 4-comp starter, then a runtime follow-up on the same session).
Results:
- ✅ Route-generality (5e77.3 skill half): WORKED. Agent quoted the new text and
  split the catch-all into a `Home` view (`/lightning/page/home`), demoting
  `LightningApp`.
- ✅ a11e.4 doc fixes: agent used `sel-probe -- 'sel'` correctly, no arg-order snag.
- ✅ 5e77.1/5e77.2 CONTENT: VALIDATED LIVE when pointed at runtime — named
  endpoints (skipped assets), extracted `first_action_state` (rsp.body) AND a
  request-side `first_action` (req.body pattern) tying /aura POSTs back to Home
  cards, classified 4 console patterns. All matched live; validate clean.
- ❌ WORKFLOW GAP → new child 5e77.4: the phase loop / Phase-3 done-checklist
  never routes to requests/messages, so the DOM run reached "done" without them.

GENUINE GAPS the runtime probe surfaced (candidate small upstream issues per
Joel's "fix speedbumps proactively"):
1. No `req.url`/query-string extraction source — action name lives in the /aura
  query; agent had to hack it from the URL-encoded req.body. CORROBORATES a9f3
  (#187, URL-component addressing). Strong second data point.
2. No message-TEXT extraction source — message `properties:` are `source: stack`
  only; can't pull a substring (e.g. chart module) out of the message string.
  NEW gap; natural sibling of #187 (a `source: message`).
3. Exception/stack path still only code-verified — a clean Home load throws
  nothing, so `source: stack` extraction wasn't live-exercised.
4. CLI friction (toolset, under 5e77): `network get` rejects `--tab` (list/console
  accept it); response bodies evict fast ("retained only briefly") so `network
  get` must follow the call closely — investigate vs #211 eager-retain; chatty
  SPAs overflow the ~1000 ring buffer ("2624 earlier entries dropped") — filter
  early, note in browser skill.

VERDICT: skill CONTENT for the spec additions is right; the actionable skill fix
is 5e77.4 (wire runtime entities into the loop). CLI/spec gaps above are toolset
/ upstream candidates.

---
▸ 2026-08-16 RE-TEST 3 (clean-slate pass on the FULL toolchain: render fix +

shadow fix + wired skills; fresh 4-comp starter after resetting shadow-era cruft).
HEADLINE: the shadow-DOM ceiling (5e77.6/9c0f) is GONE. The agent reported
"Property extraction — worked everywhere I tried" (text/text_only/attr/child-CSS/
transforms), incl. clean props on nav/flow/feed/cards; component queries resolved
for nav/cards/records/utility (shadow-aware). No shadow workarounds, no stale
memory notes — contrast run-3 where it proved shadow extraction was broken. Tree
was "the workhorse" (render fix holding); reached Step 1e runtime naturally (5e77.4
holding); split the catch-all into a specific Home route (5e77.3 holding). Reached
the skill's Done: 139 interactive / 54 T1 / 0 orphaned; 2 views, 35 comps, 3
reqs/28 props, 2 messages; validate clean. Good clean SFDC corpus now (run-3
preserved at /tmp/sfdc-corpus-run3).

RECONFIRMED toolset backlog (unchanged): a11e.2 (gap/suggest useless on Lightning
— again), 5e77.5 (network get --tab), 5e77.7 (scratch files in site root pollute
multi-coverage). Small new/again items to fold into the Monday toolset triage:
(a) `browser eval` reports JS exceptions with NO message/stack ("EvalJSON: JS
exception: Uncaught") — opaque, cost the agent two debugging cycles; (b) Aura
response bodies intermittently unavailable (getResponseBody 500 / broken pipe) —
reconfirms the #130/66f6 "bodies retained only briefly" concern; blocked live
confirmation of a request property (declared anyway per silent-omission). Not new
yaks — tracked here.

Corpus left as the agent's worked example (2 views, 31 comps, 4 reqs/15 props,
4 messages, validate clean) — good SFDC testbed. Curated 4-comp starter still at
/tmp/sfdc-corpus-backup; earlier demo at /tmp/sfdc-corpus-demo; stale installed
skills backed up at /tmp/installed-skills-backup.

---
▸ 2026-08-15 RE-TEST 2 (fresh sub-agent, from the 4-comp starter, with BOTH the

5e77.4 loop-wiring AND the a11e.1 render fix live). BOTH validated by observed
behavior:
- a11e.1 (tree fix): the agent used the annotated tree for its quality review —
  "the `[Component prop=\"val\"]` rendering made property verification a read, not
  a guess." (Run 2 couldn't — empty tree.)
- 5e77.4 (loop wiring): reached Step 1e / runtime activity NATURALLY, authored
  request `properties:` (first_action_state), extra requests, and messages.yaml,
  and listed "Runtime activity classified" in its Done checklist. (Run 2 stopped
  at 0-orphaned, never got there.)
- route generality (5e77.3): again split the catch-all into a specific Home route,
  catch-all demoted, no conflict.
Result: complete Home corpus (2 views, 47 comps, 4 reqs/38 props, 2 messages,
0 orphaned, runtime classified). Rich run-2 corpus preserved at
/tmp/sfdc-corpus-run2; current corpus is this run-3 result.

NEW findings from this run:
- 5e77.6 (NEW, meaty): property extraction can't pierce shadow DOM (extract
  re-queries live; offline model already has the attrs) — the one real quality
  ceiling, proven.
- 5e77.7 (NEW): multi-coverage conflates capture-dirs with views → phantom
  "global candidates" from a stale same-page capture.
- a11e.2 reconfirmed + concrete fix (built-in attrs/selector-candidate dump).
- Smaller (capture in skill/toolset opportunistically): `memory:` must be a LIST
  of strings — skill examples show only prose, agent hit a validate error (small
  authoring-skill doc fix; could fold into #223 or a follow-up); `coverage`
  only accepts the canonical `<snap>.snap.tree.json` companion name (a `--tree-out`
  with a custom name is silently skipped); `network get` still rejects `--tab`
  (5e77.5); coverage's "interactive" set has no documented definition; sel-probe's
  live/offline divergence warning misattributes the cause (says placeholder/SVG,
  it's really a shadow boundary).

---
▸ 2026-08-18T15:12:44Z

Shorn: skills runtime-entity + route-generality update landed in PR #223 (merged). All children (.1/.2/.3/.4/.8) shorn. Remaining post-landing step — re-vendor into the subtext bundle + bump the @sightmap/sightmap pin — is tracked in the subtext repo (see subtext re-vendor yak), not here.

---
▸ 2026-08-18 SHORN (state reconciliation). All children resolved: 5e77.1/.2/.3/.4/.8

shorn, 5e77.6 dead (subsumed by the shadow-DOM work / 9c0f). The skill update
shipped in #223 (source #222, merged). NOTE: the NEWER skill changes from the
efficacy branch — the multi-instance discriminator rule (d5b0 thread 1) and the
`explain` tool docs — are NOT part of 5e77; they ride with their own efficacy-branch
commits/PRs. 5e77's own scope is complete.
