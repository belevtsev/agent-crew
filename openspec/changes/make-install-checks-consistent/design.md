# F02 · Make installer previews and diagnostics trustworthy

[Proposal](proposal.md) · [Design](design.md) · [Acceptance](specs/installation-previews/spec.md) · [Checklist](tasks.md) · [Roadmap](../../crew-reliability/README.md)

## Context

An operator must be able to tell what will be undone and whether it can be restored. A success message can otherwise hide a broken backup, a missed shared-client warning or two role definitions for one name.

## Goals / Non-Goals

Cover managed roles, skills, client preferences, the Claude delegation rule and current shared folders. Keep automatic selection limited to Codex and Claude Code.

## Decisions

1. Derive preview and apply from the same validated current-build plan. Read every needed backup during planning, then verify again while staging. Never print preference contents. Ordinary prior files belong to the owner even when their contents happen to match the package.

2. Read transaction identity per client. A first installation has a real pre-install state but no predecessor transaction. Restoring that state may remove newly created files or return explicitly replaced personal files.

3. Use the current target list that committed the undo to compute shared-folder warnings. A recovery command can name different clients. Report what was restored without rolling back another transaction.

4. The shell and doctor need a common outcome on a custom TOML declaration. Keep fresh setup independent of a Python interpreter. When parsing is uncertain, stop with an actionable incomplete-scan result.

## Delivery order

- [FIX-I3-01 · Validate restore sources during preview](../../crew-reliability/stories/FIX-I3-01.md) — after [FIX-I2-02](../../crew-reliability/stories/FIX-I2-02.md).
- [FIX-I3-02 · Recheck backups and edits at the write boundary](../../crew-reliability/stories/FIX-I3-02.md) — after [FIX-I3-01](../../crew-reliability/stories/FIX-I3-01.md), [FIX-I1-03](../../crew-reliability/stories/FIX-I1-03.md).
- [FIX-I4-01 · Show the exact transaction for each undo](../../crew-reliability/stories/FIX-I4-01.md) — after [FIX-I2-02](../../crew-reliability/stories/FIX-I2-02.md).
- [FIX-I5-01 · Report shared skill conflicts after committed recovery](../../crew-reliability/stories/FIX-I5-01.md) — after [FIX-I1-03](../../crew-reliability/stories/FIX-I1-03.md).
- [FIX-I6-01 · Define one interpretation of personal Codex role names](../../crew-reliability/stories/FIX-I6-01.md) — ready independently.
- [FIX-I6-02 · Enforce duplicate decisions in every installer mode](../../crew-reliability/stories/FIX-I6-02.md) — after [FIX-I6-01](../../crew-reliability/stories/FIX-I6-01.md).

Only the named story dependencies are required. Independent stories may start before another checklist is complete.

## Risks / Trade-offs

An edit between preview and apply can invalidate an earlier plan. Recheck the affected paths before mutation and preserve subsequent edits.

## Verification

- [FIX-I3-01](../../crew-reliability/stories/FIX-I3-01.md) — Compare diagnostics and unchanged profiles, transaction inventory and heads for preview and apply on each file type.
- [FIX-I3-02](../../crew-reliability/stories/FIX-I3-02.md) — Collect a deterministic race trace and compare before and after snapshots, including backup identities and pending state.
- [FIX-I4-01](../../crew-reliability/stories/FIX-I4-01.md) — Keep two successive same-build previews, the matching applied head IDs and the no-mutation comparison for preview.
- [FIX-I5-01](../../crew-reliability/stories/FIX-I5-01.md) — Compare messages, restored heads and remaining readers after normal completion, a handled signal and a hard stop.
- [FIX-I6-01](../../crew-reliability/stories/FIX-I6-01.md) — Retain the declaration matrix showing canonical names and explicit scan errors. Record whether an interpreter was started for the empty case.
- [FIX-I6-02](../../crew-reliability/stories/FIX-I6-02.md) — Record exits and stable diagnostic categories for each mode and prove that denied operations preserve the profile and receipts.

Use [the verification guide](../../crew-reliability/verification.md) for evidence handling, independent review and release boundaries. [The fresh-install decision](../../crew-reliability/scope.md) governs any older rollout examples.
