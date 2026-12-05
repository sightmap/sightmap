---
id: sightmap-b7e2.6
title: messages can't match/extract on exception stack traces (Message.Stack + MessageDef
status: shorn
type: feature
priority: 2
created: '2026-08-13T00:00:00Z'
parent: sightmap-b7e2
tags:
- runtime-evaluation
- spec
source: https://github.com/sightmap/sightmap/issues/206
---

The message analogue of #205's request-body gap, same "records faithful to defs"
principle from #160's Def/Record/Match/properties symmetry. MessageDef matches on
level + a regex over the record's text, and the observed record is
Message{Index,Tab,Level,Text,Ts}. An uncaught exception's stack — its throwing
origin and frames — is dropped, so a corpus can't classify an exception by where
it came from, nor extract the failing location.

## Record side (additive, lib)

    Message{ ...existing... Stack []Frame }   // empty for non-exceptions
    Frame{ Function, File string; Line, Column int }

## Def side (small SEP-0006 follow-on — SPEC change)

Give MessageDef a stack-addressing properties[] mirroring SEP-0005's
source/field/pattern — e.g. source: stack, field: top.file (or a frame index),
optional pattern — so an exception can be named/classified by origin and its
location extracted. This touches spec/v1/schema.md + sightmap.schema.json +
validate_message.go + a conformance fixture. Decide whether it needs a full SEP
or rides as a schema.md addendum to SEP-0006 (issue calls it a "small follow-on";
confirm with Joel — leaning addendum, not a new SEP, since it reuses the exact
SEP-0005 source/field/pattern vocabulary rather than inventing one).

## Matching/extraction

Extend the message runtime half (MessagesForRecord, landed in b7e2.1/v0.21.0): a
stack-addressing property resolves against rec.Stack. Reuse the SEP-0005 resolver
shape (field addressing a frame -> string -> optional pattern -> transform). The
"stack" source is the message-side sibling of req.body/rsp.body.

## Capture side (NOT this yak)

The collector already receives CDP Runtime.exceptionThrown stackTrace.callFrames
but drops them; populating Message.Stack from that is #130 / [sightmap-66f6](/sightmap/yaks/66/sightmap-66f6.md) (the
same capture yak that owns response headers/bodies for #205). This yak is the
lib record + def + resolver; capture is 66f6.

## Sequencing

Sibling of b7e2.2 (#205) under the b7e2 herd. Lib (record + resolver) is what
Subtext pulls; do the def/spec addendum in the same PR since matching needs it.
Parent: [sightmap-b7e2](/sightmap/yaks/b7/sightmap-b7e2.md).

---
▸ 2026-08-13 PR #208 up (feat/message-stack-extraction), STACKED on #207

(base feat/request-record-extraction; gh stack #209), closes #206. Message gains
Stack []Frame + Frame{Function,File,Line,Column} (records.go, omitempty). MessageDef
gains Properties []MessagePropertyDef (source=stack only; field "<frame>.<attr>",
frame=top|N, attr=function/file/line/column; field REQUIRED). message_extract.go:
MessageDef.ExtractProperties reusing #207's applyPattern+ApplyTransform;
MessagesForRecord folds into MessageMatch.Properties (new field → parity with
Component/RequestMatch). Validation: message-property-{invalid-name,source-invalid,
no-field,pattern-invalid}. SEP-0006 addendum: schema.md Message-properties section +
conformance clauses, schema.json messageProperty $def (surgical insert), docs synced,
020-message-properties fixture (ajv + Go glob). No new SEP (Joel: no SEP spam;
reuses SEP-0005 vocab). Pure lib+spec, exhaustive tests, changeset (minor). Capture
side (populate Stack from Runtime.exceptionThrown callFrames) stays #130/66f6. Shear
on merge.

---
▸ 2026-08-13 Subtext-review feedback addressed on #208:

- FIX (line/column 0 vs absent): Frame.Line/Column are now *int. nil = not
  captured -> silent omit; a captured 0 (CDP lineNumber is 0-based, so 0 is a
  real location) -> resolves to "0". Joel: don't treat 0~=absent ("old-school
  C-ism"). Added tests for both the captured-0 and unset-omits cases.
- Also scrubbed the one adjacent normative-spec product-name mention in
  schema.md's conformance clause (the `description` MAY line).
- transform-enum-vs-ApplyTransform gap: NON-issue per Joel ("nuke transform from
  orbit" later) -> no action; pre-existing + symmetric across all 3 property types.
- negative-path conformance fixture: skipped (my call) — schema required/enum/
  additionalProperties + Go unit tests already cover rejection; matches #207/018.

▸ 2026-08-13 SEP-prose product-name scrub FOLDED into #208 (Joel: "smuggle the
wording tweaks into this PR for simplicity"). PR #210 closed + branch deleted.
#208 now carries three commits: stack extraction + line-0 *int fix + SEP scrub
(0004/0005/0006/0007). All Subtext mentions gone from spec/ except two standalone
Fullstory RATIONALE citations (SEP-0005 NetworkBodySelection.path, SEP-0001
empirical-basis) still flagged for Joel's call. Standalone scrub-names yak removed.

---
▸ 2026-08-13 SHORN — PR #208 merged (v0.23.0). Message.Stack + Frame, MessageDef stack properties[], spec addendum + conformance fixture all landed.
