# F05 · Verify model costs, test order and reviewer independence

[Proposal](proposal.md) · [Design](design.md) · [Acceptance](specs/evaluation-evidence-integrity/spec.md) · [Checklist](tasks.md) · [Roadmap](../../crew-reliability/README.md)

Findings · [E1](../../crew-reliability/findings.md#e1), [E2](../../crew-reliability/findings.md#e2), [E3](../../crew-reliability/findings.md#e3)
Review · Critical · Proposed lead `coder_pro`

## Why

An answer can be factually correct while its reported cost, verification sequence or independence claim is wrong. Each conclusion needs its own observable evidence.

## What Changes

- [FIX-E1-01 · Retain the model behind coordinator token increases](../../crew-reliability/stories/FIX-E1-01.md).
- [FIX-E1-02 · Withhold savings on ambiguous root evidence](../../crew-reliability/stories/FIX-E1-02.md).
- [FIX-E2-01 · Capture both verification commands and observed counts](../../crew-reliability/stories/FIX-E2-01.md).
- [FIX-E2-02 · Require verifier completion before coordinator execution](../../crew-reliability/stories/FIX-E2-02.md).
- [FIX-E3-01 · Reject previous reviewers at dispatch across revisions](../../crew-reliability/stories/FIX-E3-01.md).
- [FIX-E3-02 · Make all scoring paths agree on reviewer identity](../../crew-reliability/stories/FIX-E3-02.md).

## Capabilities

### New Capabilities

- `evaluation-evidence-integrity`: Use synthetic client events for Codex and Claude Code. Root cost attribution applies to Codex. Correctness checks can finish without pricing. No live sessions, provider credentials or retrospective conversion of old reports are required.

## Impact

Partial schema deployment could reject every new report. Stage internal parsers with fixtures first and switch each producer and its consumers together once they agree.

### Dependencies

No other change supplies a prerequisite.

Only the named story dependencies are required. Independent stories may start before another checklist is complete.

[Scope decisions](../../crew-reliability/scope.md) · [Verification and release decisions](../../crew-reliability/verification.md)
