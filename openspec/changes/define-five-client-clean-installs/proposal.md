# F08 · Keep all five clients in the clean-install contract

[Proposal](proposal.md) · [Design](design.md) · [Acceptance](specs/five-client-installation-contract/spec.md) · [Checklist](tasks.md) · [Roadmap](../../crew-reliability/README.md)

Findings · [M1](../../crew-reliability/findings.md#m1)
Review · Critical · Proposed lead `coder_pro`

## Why

The checkout supports five installation targets. The earlier Go plan covers two. A fresh start removes the need to import historical state but does not remove current clients, personal settings or the need to undo this build.

## What Changes

- [FIX-M1-01 · Specify the five-client installation matrix](../../crew-reliability/stories/FIX-M1-01.md).
- [FIX-M1-02 · Exercise fresh setup and diagnostics for all current clients](../../crew-reliability/stories/FIX-M1-02.md).
- [FIX-M1-03 · Verify selective undo across the five-client matrix](../../crew-reliability/stories/FIX-M1-03.md).
- [FIX-M1-04 · Carry the clean-install contract into the native plan](../../crew-reliability/stories/FIX-M1-04.md).

## Capabilities

### New Capabilities

- `five-client-installation-contract`: Close M1 with a reviewed five-client contract, an independent current-build matrix and updated future acceptance requirements. Executing the future native matrix is a replacement gate, outside the repairs to the present installer.

## Impact

The previous plan mentions old receipts and upgrade tests. A crosswalk must identify exactly which acceptance clauses are superseded and keep unrelated pilot and release controls in force.

### Dependencies

- [FIX-M1-02](../../crew-reliability/stories/FIX-M1-02.md) needs [FIX-I6-02](../../crew-reliability/stories/FIX-I6-02.md).
- [FIX-M1-03](../../crew-reliability/stories/FIX-M1-03.md) needs [FIX-I3-02](../../crew-reliability/stories/FIX-I3-02.md), [FIX-I4-01](../../crew-reliability/stories/FIX-I4-01.md), [FIX-I5-01](../../crew-reliability/stories/FIX-I5-01.md).

Only the named story dependencies are required. Independent stories may start before another checklist is complete.

[Scope decisions](../../crew-reliability/scope.md) · [Verification and release decisions](../../crew-reliability/verification.md)
