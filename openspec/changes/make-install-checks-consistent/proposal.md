# F02 · Make installer previews and diagnostics trustworthy

[Proposal](proposal.md) · [Design](design.md) · [Acceptance](specs/installation-previews/spec.md) · [Checklist](tasks.md) · [Roadmap](../../crew-reliability/README.md)

Findings · [I3](../../crew-reliability/findings.md#i3), [I4](../../crew-reliability/findings.md#i4), [I5](../../crew-reliability/findings.md#i5), [I6](../../crew-reliability/findings.md#i6)
Review · Critical · Proposed lead `coder_pro`

## Why

An operator must be able to tell what will be undone and whether it can be restored. A success message can otherwise hide a broken backup, a missed shared-client warning or two role definitions for one name.

## What Changes

- [FIX-I3-01 · Validate restore sources during preview](../../crew-reliability/stories/FIX-I3-01.md).
- [FIX-I3-02 · Recheck backups and edits at the write boundary](../../crew-reliability/stories/FIX-I3-02.md).
- [FIX-I4-01 · Show the exact transaction for each undo](../../crew-reliability/stories/FIX-I4-01.md).
- [FIX-I5-01 · Report shared skill conflicts after committed recovery](../../crew-reliability/stories/FIX-I5-01.md).
- [FIX-I6-01 · Define one interpretation of personal Codex role names](../../crew-reliability/stories/FIX-I6-01.md).
- [FIX-I6-02 · Enforce duplicate decisions in every installer mode](../../crew-reliability/stories/FIX-I6-02.md).

## Capabilities

### New Capabilities

- `installation-previews`: Cover managed roles, skills, client preferences, the Claude delegation rule and current shared folders. Keep automatic selection limited to Codex and Claude Code.

## Impact

An edit between preview and apply can invalidate an earlier plan. Recheck the affected paths before mutation and preserve subsequent edits.

### Dependencies

- [FIX-I3-01](../../crew-reliability/stories/FIX-I3-01.md) needs [FIX-I2-02](../../crew-reliability/stories/FIX-I2-02.md).
- [FIX-I3-02](../../crew-reliability/stories/FIX-I3-02.md) needs [FIX-I1-03](../../crew-reliability/stories/FIX-I1-03.md).
- [FIX-I4-01](../../crew-reliability/stories/FIX-I4-01.md) needs [FIX-I2-02](../../crew-reliability/stories/FIX-I2-02.md).
- [FIX-I5-01](../../crew-reliability/stories/FIX-I5-01.md) needs [FIX-I1-03](../../crew-reliability/stories/FIX-I1-03.md).

Only the named story dependencies are required. Independent stories may start before another checklist is complete.

[Scope decisions](../../crew-reliability/scope.md) · [Verification and release decisions](../../crew-reliability/verification.md)
