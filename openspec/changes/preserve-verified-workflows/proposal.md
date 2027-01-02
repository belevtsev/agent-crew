# F07 · Align Git checks, routing and review instructions

[Proposal](proposal.md) · [Design](design.md) · [Acceptance](specs/workflow-review-integrity/spec.md) · [Checklist](tasks.md) · [Roadmap](../../crew-reliability/README.md)

Findings · [W1](../../crew-reliability/findings.md#w1), [W2](../../crew-reliability/findings.md#w2), [W3](../../crew-reliability/findings.md#w3)
Review · Critical · Proposed lead `coder_pro`

## Why

Local verification can see a runnable script that Git will not reproduce. A caller’s Git settings can also hide a required map. Evidence-only audits need an independent challenge even when no patch exists.

## What Changes

- [FIX-W1-01 · Compare executable modes when capturing a candidate](../../crew-reliability/stories/FIX-W1-01.md).
- [FIX-W1-02 · Detect mode drift through final readback](../../crew-reliability/stories/FIX-W1-02.md).
- [FIX-W2-01 · Isolate route matching from inherited Git options](../../crew-reliability/stories/FIX-W2-01.md).
- [FIX-W3-01 · Reproduce the audit and change-review distinction](../../crew-reliability/stories/FIX-W3-01.md).
- [FIX-W3-02 · Publish consistent instructions for both review modes](../../crew-reliability/stories/FIX-W3-02.md).

## Capabilities

### New Capabilities

- `workflow-review-integrity`: Include both Git workflows, the routing helper and both reviewer roles. The existing requirement to justify changed instructions and check generated client outputs applies.

## Impact

A permissive audit exception must never allow a missing patch to be treated as an audit. An unrepresentable file mode or uncertain route holds the affected step.

### Dependencies

No other change supplies a prerequisite.

Only the named story dependencies are required. Independent stories may start before another checklist is complete.

[Scope decisions](../../crew-reliability/scope.md) · [Verification and release decisions](../../crew-reliability/verification.md)
