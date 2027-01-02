# F01 · Protect shared writes and rollback records

[Proposal](proposal.md) · [Design](design.md) · [Acceptance](specs/fresh-install-transactions/spec.md) · [Checklist](tasks.md) · [Roadmap](../../crew-reliability/README.md)

Findings · [I1](../../crew-reliability/findings.md#i1), [I2](../../crew-reliability/findings.md#i2)
Review · Critical · Proposed lead `coder_pro`

## Why

Two Codex profiles can write the same skill through different state directories. A failed writer can erase a successful one. Separately, a short operation list can let rollback discard its only receipt.

## What Changes

- [FIX-I1-01 · Serialize writers that share destinations](../../crew-reliability/stories/FIX-I1-01.md).
- [FIX-I2-01 · Seal each transaction before activation](../../crew-reliability/stories/FIX-I2-01.md).
- [FIX-I2-02 · Reject damaged records before restoring files](../../crew-reliability/stories/FIX-I2-02.md).
- [FIX-I1-02 · Record which writes the installer owns](../../crew-reliability/stories/FIX-I1-02.md).
- [FIX-I1-03 · Recover only writes owned by the interrupted transaction](../../crew-reliability/stories/FIX-I1-03.md).

## Capabilities

### New Capabilities

- `fresh-install-transactions`: Include installation, interrupted recovery and undo for the candidate that created the state. Preserve the current generated installer and the no-Python clean path. Exclude import of any previous release or old transaction format.

## Impact

Two writers may encounter abandoned reservations after a crash. Block only the affected work, identify its transaction, and never delete a reservation solely because a different installation produced identical bytes.

### Dependencies

No other change supplies a prerequisite.

Only the named story dependencies are required. Independent stories may start before another checklist is complete.

[Scope decisions](../../crew-reliability/scope.md) · [Verification and release decisions](../../crew-reliability/verification.md)
