# F09 · Qualify current assets and independent publication channels

[Proposal](proposal.md) · [Design](design.md) · [Acceptance](specs/fresh-release-qualification/spec.md) · [Checklist](tasks.md) · [Roadmap](../../crew-reliability/README.md)

Findings · [R2](../../crew-reliability/findings.md#r2), [R1](../../crew-reliability/findings.md#r1), [R3](../../crew-reliability/findings.md#r3)
Review · Critical · Proposed lead `coder_pro`

## Why

Manual checks can succeed without an exact commit. Standalone and marketplace publication can diverge. The old upgrade rehearsal does not test the newly requested clean-install contract.

## What Changes

- [FIX-R2-01 · Bind every release preflight to a clean full commit](../../crew-reliability/stories/FIX-R2-01.md).
- [FIX-R1-01 · Separate standalone and served marketplace versions](../../crew-reliability/stories/FIX-R1-01.md).
- [FIX-R1-02 · Validate the role link where users actually install it](../../crew-reliability/stories/FIX-R1-02.md).
- [FIX-R3-01 · Rehearse a clean balanced install and undo](../../crew-reliability/stories/FIX-R3-01.md).
- [FIX-R3-02 · Exercise current-build interruption and recovery](../../crew-reliability/stories/FIX-R3-02.md).
- [FIX-R3-03 · Replace old package execution in both release workflow paths](../../crew-reliability/stories/FIX-R3-03.md).

## Capabilities

### New Capabilities

- `fresh-release-qualification`: R3 replaces the old predecessor-installation request. Include default and balanced fresh setup, repeat, interruption, undo and verified readback on macOS and Linux. Preserve ordinary macOS, the full Validate matrix and existing publication safeguards.

## Impact

A channel can fail after another has become public. Report the split accurately and prevent stale role instructions from being paired with an unrelated installer. Leave published tags immutable.

### Dependencies

- [FIX-R3-01](../../crew-reliability/stories/FIX-R3-01.md) needs [FIX-I3-02](../../crew-reliability/stories/FIX-I3-02.md), [FIX-I4-01](../../crew-reliability/stories/FIX-I4-01.md), [FIX-M1-02](../../crew-reliability/stories/FIX-M1-02.md).
- [FIX-R3-02](../../crew-reliability/stories/FIX-R3-02.md) needs [FIX-M1-03](../../crew-reliability/stories/FIX-M1-03.md).

Only the named story dependencies are required. Independent stories may start before another checklist is complete.

[Scope decisions](../../crew-reliability/scope.md) · [Verification and release decisions](../../crew-reliability/verification.md)
