# F06 · Stop invalid evaluation runs before further spending

[Proposal](proposal.md) · [Design](design.md) · [Acceptance](specs/evaluation-run-admission/spec.md) · [Checklist](tasks.md) · [Roadmap](../../crew-reliability/README.md)

Findings · [E4](../../crew-reliability/findings.md#e4), [E5](../../crew-reliability/findings.md#e5), [E6](../../crew-reliability/findings.md#e6)
Review · Critical · Proposed lead `coder_pro`

## Why

The main runner can accept a read-only roster that the independent checker refuses. Repeated case names can also fail after a launch. Standalone output has a different purpose from evidence tied to a reviewed source revision.

## What Changes

- [FIX-E4-01 · Align read-only role rules across both scorers](../../crew-reliability/stories/FIX-E4-01.md).
- [FIX-E4-02 · Stop collection before an invalid follow-on suite](../../crew-reliability/stories/FIX-E4-02.md).
- [FIX-E5-01 · Reject duplicate case names before reservation](../../crew-reliability/stories/FIX-E5-01.md).
- [FIX-E6-01 · Explain which reports qualify for evidence checks](../../crew-reliability/stories/FIX-E6-01.md).
- [FIX-E4-03 · Reconcile saved and live comparison evidence offline](../../crew-reliability/stories/FIX-E4-03.md).

## Capabilities

### New Capabilities

- `evaluation-run-admission`: All proposed checks use stubs, synthetic reports and disabled model access. Coherent offline evidence is a prerequisite for relying on future comparisons. It never authorizes spending.

## Impact

Failure after the first suite must not erase recorded cost or publish a complete pair. Test partial output and retry identity separately from case correctness.

### Dependencies

- [FIX-E4-03](../../crew-reliability/stories/FIX-E4-03.md) needs [FIX-E1-02](../../crew-reliability/stories/FIX-E1-02.md), [FIX-E2-02](../../crew-reliability/stories/FIX-E2-02.md), [FIX-E3-02](../../crew-reliability/stories/FIX-E3-02.md).

Only the named story dependencies are required. Independent stories may start before another checklist is complete.

[Scope decisions](../../crew-reliability/scope.md) · [Verification and release decisions](../../crew-reliability/verification.md)
