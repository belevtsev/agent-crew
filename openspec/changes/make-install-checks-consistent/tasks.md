# F02 · Make installer previews and diagnostics trustworthy

[Proposal](proposal.md) · [Design](design.md) · [Acceptance](specs/installation-previews/spec.md) · [Checklist](tasks.md) · [Roadmap](../../crew-reliability/README.md)

Findings · [I3](../../crew-reliability/findings.md#i3), [I4](../../crew-reliability/findings.md#i4), [I5](../../crew-reliability/findings.md#i5), [I6](../../crew-reliability/findings.md#i6)
Review · Critical · Proposed lead `coder_pro`

## Prerequisites

- [FIX-I3-01](../../crew-reliability/stories/FIX-I3-01.md) needs [FIX-I2-02](../../crew-reliability/stories/FIX-I2-02.md).
- [FIX-I3-02](../../crew-reliability/stories/FIX-I3-02.md) needs [FIX-I1-03](../../crew-reliability/stories/FIX-I1-03.md).
- [FIX-I4-01](../../crew-reliability/stories/FIX-I4-01.md) needs [FIX-I2-02](../../crew-reliability/stories/FIX-I2-02.md).
- [FIX-I5-01](../../crew-reliability/stories/FIX-I5-01.md) needs [FIX-I1-03](../../crew-reliability/stories/FIX-I1-03.md).

Only the named story dependencies are required. Independent stories may start before another checklist is complete.

Each pair covers one story. Start with the failing control or record why a characterization or measurement is appropriate. Keep both tasks open until the [required evidence and review](../../crew-reliability/verification.md) exist.

## 1. FIX-I3-01 Validate restore sources during preview

[Story](../../crew-reliability/stories/FIX-I3-01.md) · [Acceptance](specs/installation-previews/spec.md#requirement-fix-i3-01-validate-restore-sources-during-preview) · P2 · Depends on [FIX-I2-02](../../crew-reliability/stories/FIX-I2-02.md)

- [ ] 1.1 Use a fresh profile with an authorized replacement of a personal file. Resolve the expected backup path and compare its digest while planning. Exempt files the transaction created and files already in their desired state.
- [ ] 1.2 Compare diagnostics and unchanged profiles, transaction inventory and heads for preview and apply on each file type.

## 2. FIX-I3-02 Recheck backups and edits at the write boundary

[Story](../../crew-reliability/stories/FIX-I3-02.md) · [Acceptance](specs/installation-previews/spec.md#requirement-fix-i3-02-recheck-backups-and-edits-at-the-write-boundary) · P2 · Depends on [FIX-I3-01](../../crew-reliability/stories/FIX-I3-01.md), [FIX-I1-03](../../crew-reliability/stories/FIX-I1-03.md)

- [ ] 2.1 Retain staging and final validation, share the selected target snapshot with the recovery logic and preserve the existing preference edit protections.
- [ ] 2.2 Collect a deterministic race trace and compare before and after snapshots, including backup identities and pending state.

## 3. FIX-I4-01 Show the exact transaction for each undo

[Story](../../crew-reliability/stories/FIX-I4-01.md) · [Acceptance](specs/installation-previews/spec.md#requirement-fix-i4-01-show-the-exact-transaction-for-each-undo) · P2 · Depends on [FIX-I2-02](../../crew-reliability/stories/FIX-I2-02.md)

- [ ] 3.1 Render identities taken from the verified journal. Include IDs as well as versions, intended file operations and a separate line for a checkpoint with no file operations. Align both plugin removal instructions.
- [ ] 3.2 Keep two successive same-build previews, the matching applied head IDs and the no-mutation comparison for preview.

## 4. FIX-I5-01 Report shared skill conflicts after committed recovery

[Story](../../crew-reliability/stories/FIX-I5-01.md) · [Acceptance](specs/installation-previews/spec.md#requirement-fix-i5-01-report-shared-skill-conflicts-after-committed-recovery) · P2 · Depends on [FIX-I1-03](../../crew-reliability/stories/FIX-I1-03.md)

- [ ] 4.1 Reuse the read-only notification with the recorded rollback targets, including when a later command differs. Preserve the committed-head retry guard and report an incomplete inspection separately from a failed undo.
- [ ] 4.2 Compare messages, restored heads and remaining readers after normal completion, a handled signal and a hard stop.

## 5. FIX-I6-01 Define one interpretation of personal Codex role names

[Story](../../crew-reliability/stories/FIX-I6-01.md) · [Acceptance](specs/installation-previews/spec.md#requirement-fix-i6-01-define-one-interpretation-of-personal-codex-role-names) · P2 · Depends on no earlier story

- [ ] 5.1 Create a shared set of expected declarations, including quoted keys, multiline strings, escapes, comments, unrelated tables, malformed files and an empty agents directory. Check both readers against those expectations.
- [ ] 5.2 Retain the declaration matrix showing canonical names and explicit scan errors. Record whether an interpreter was started for the empty case.

## 6. FIX-I6-02 Enforce duplicate decisions in every installer mode

[Story](../../crew-reliability/stories/FIX-I6-02.md) · [Acceptance](specs/installation-previews/spec.md#requirement-fix-i6-02-enforce-duplicate-decisions-in-every-installer-mode) · P2 · Depends on [FIX-I6-01](../../crew-reliability/stories/FIX-I6-01.md)

- [ ] 6.1 Apply the declaration outcomes to each path and preserve the distinction between a personal duplicate and a managed destination eligible for replacement.
- [ ] 6.2 Record exits and stable diagnostic categories for each mode and prove that denied operations preserve the profile and receipts.
